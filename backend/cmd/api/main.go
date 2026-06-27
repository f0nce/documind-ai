package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"documind-ai/backend/internal/auth"
	"documind-ai/backend/internal/authorization"
	"documind-ai/backend/internal/chat"
	"documind-ai/backend/internal/common"
	"documind-ai/backend/internal/config"
	"documind-ai/backend/internal/db"
	"documind-ai/backend/internal/documents"
	authmw "documind-ai/backend/internal/middleware"
	"documind-ai/backend/internal/queue"
	"documind-ai/backend/internal/search"
	"documind-ai/backend/internal/storage"
	"documind-ai/backend/internal/workspaces"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()
	ctx := contextWithSignals()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	must(err)
	store, err := storage.New(ctx, cfg.MinIO)
	must(err)
	publisher, err := queue.New(cfg.NATSURL)
	must(err)

	authSvc := auth.Service{DB: pool, Secret: []byte(cfg.JWTSecret), AccessTTL: cfg.AccessTTL, RefreshTTL: cfg.RefreshTTL}
	authz := authorization.Service{DB: pool}
	docs := documents.Handler{DB: pool, Store: store, Queue: publisher, Authz: authz}
	ws := workspaces.Handler{DB: pool, Authz: authz}
	chatHandler := chat.Handler{DB: pool, AIWorkerURL: cfg.AIWorkerURL, Authz: authz}
	searchHandler := search.Handler{AIWorkerURL: cfg.AIWorkerURL, DB: pool}

	r := chi.NewRouter()
	r.Use(chimw.Logger)
	r.Use(cors)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { common.JSON(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/swagger/doc.json", swagger)

	r.Route("/api", func(r chi.Router) {
		r.Post("/auth/register", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Email    string `json:"email"`
				Password string `json:"password"`
				FullName string `json:"fullName"`
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil {
				common.Error(w, 400, "invalid request")
				return
			}
			user, token, refresh, err := authSvc.Register(r.Context(), req.Email, req.Password, req.FullName)
			if err != nil {
				common.Error(w, 400, err.Error())
				return
			}
			common.JSON(w, 201, map[string]any{"user": user, "access_token": token, "refresh_token": refresh})
		})
		r.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil {
				common.Error(w, 400, "invalid request")
				return
			}
			user, token, refresh, err := authSvc.Login(r.Context(), req.Email, req.Password)
			if err != nil {
				common.Error(w, 401, err.Error())
				return
			}
			common.JSON(w, 200, map[string]any{"user": user, "access_token": token, "refresh_token": refresh})
		})
		r.Post("/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				RefreshToken string `json:"refresh_token"`
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || req.RefreshToken == "" {
				common.Error(w, 400, "refresh_token is required")
				return
			}
			access, refresh, err := authSvc.Refresh(r.Context(), req.RefreshToken)
			if err != nil {
				common.Error(w, 401, err.Error())
				return
			}
			common.JSON(w, 200, map[string]string{"access_token": access, "refresh_token": refresh})
		})

		r.Group(func(r chi.Router) {
			r.Use(authmw.Auth([]byte(cfg.JWTSecret)))
			r.Post("/auth/logout", func(w http.ResponseWriter, r *http.Request) {
				var req struct {
					RefreshToken string `json:"refresh_token"`
				}
				if json.NewDecoder(r.Body).Decode(&req) != nil || req.RefreshToken == "" {
					common.Error(w, 400, "refresh_token is required")
					return
				}
				if err := authSvc.Logout(r.Context(), req.RefreshToken); err != nil {
					common.Error(w, 500, err.Error())
					return
				}
				common.JSON(w, 200, map[string]string{"status": "logged out"})
			})
			r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
				var email, fullName string
				var isAdmin bool
				if err := pool.QueryRow(r.Context(), `SELECT email,COALESCE(full_name,''),is_admin FROM users WHERE id=$1`, authmw.UserID(r)).Scan(&email, &fullName, &isAdmin); err != nil {
					common.Error(w, 404, "user not found")
					return
				}
				common.JSON(w, 200, map[string]any{"id": authmw.UserID(r), "email": email, "full_name": fullName, "is_admin": isAdmin})
			})
			r.Post("/workspaces", ws.Create)
			r.Get("/workspaces", ws.List)
			r.Get("/workspaces/{id}", ws.Members)
			r.Post("/workspaces/{id}/invite", ws.Invite)
			r.Get("/workspaces/{id}/members", ws.Members)
			r.Patch("/workspaces/{id}/members/{memberId}/role", ws.UpdateRole)
			r.Delete("/workspaces/{id}/members/{memberId}", ws.DeleteMember)
			r.Post("/documents/upload", docs.Upload)
			r.Get("/documents", docs.List)
			r.Get("/documents/{id}", docs.Get)
			r.Patch("/documents/{id}", docs.Patch)
			r.Delete("/documents/{id}", docs.Delete)
			r.Get("/documents/{id}/status", docs.Get)
			r.Post("/documents/{id}/chat", chatHandler.Ask)
			r.Get("/documents/{id}/messages", chatHandler.Messages)
			r.Post("/search", searchHandler.Search)
			r.Get("/dashboard/stats", dashboard(pool))
			r.Get("/activity", activity(pool))
			r.Route("/admin", func(r chi.Router) {
				r.Use(requireAdmin(pool))
				r.Get("/users", adminUsers(pool))
				r.Get("/documents", adminDocuments(pool))
				r.Get("/ai-requests", aiRequests(pool))
			})
		})
	})

	log.Printf("DocuMind API listening on :%s", cfg.Port)
	must(http.ListenAndServe(":"+cfg.Port, r))
}

func contextWithSignals() context.Context {
	ctx, _ := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	return ctx
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func dashboard(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var total, processed, failed, requests int
		userID := authmw.UserID(r)
		_ = pool.QueryRow(r.Context(), `SELECT count(*) FROM documents d JOIN workspace_members wm ON wm.workspace_id=d.workspace_id WHERE wm.user_id=$1`, userID).Scan(&total)
		_ = pool.QueryRow(r.Context(), `SELECT count(*) FROM documents d JOIN workspace_members wm ON wm.workspace_id=d.workspace_id WHERE wm.user_id=$1 AND d.status='indexed'`, userID).Scan(&processed)
		_ = pool.QueryRow(r.Context(), `SELECT count(*) FROM documents d JOIN workspace_members wm ON wm.workspace_id=d.workspace_id WHERE wm.user_id=$1 AND d.status='failed'`, userID).Scan(&failed)
		_ = pool.QueryRow(r.Context(), `SELECT count(*) FROM ai_requests ar JOIN documents d ON d.id=ar.document_id JOIN workspace_members wm ON wm.workspace_id=d.workspace_id WHERE wm.user_id=$1`, userID).Scan(&requests)
		common.JSON(w, 200, map[string]int{"total_documents": total, "processed_documents": processed, "failed_documents": failed, "total_ai_requests": requests})
	}
}

func activity(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `SELECT al.action,al.metadata,al.created_at FROM activity_logs al JOIN workspace_members wm ON wm.workspace_id=al.workspace_id WHERE wm.user_id=$1 ORDER BY al.created_at DESC LIMIT 20`, authmw.UserID(r))
		if err != nil {
			common.Error(w, 500, err.Error())
			return
		}
		defer rows.Close()
		items := []map[string]any{}
		for rows.Next() {
			var action, created string
			var metadata map[string]any
			_ = rows.Scan(&action, &metadata, &created)
			items = append(items, map[string]any{"action": action, "metadata": metadata, "created_at": created})
		}
		common.JSON(w, 200, items)
	}
}

func requireAdmin(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var isAdmin bool
			if err := pool.QueryRow(r.Context(), `SELECT is_admin FROM users WHERE id=$1`, authmw.UserID(r)).Scan(&isAdmin); err != nil || !isAdmin {
				common.Error(w, http.StatusForbidden, "admin access required")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func adminDocuments(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `SELECT id,title,file_name,file_type,file_size,status,COALESCE(summary,''),tags,created_at FROM documents ORDER BY created_at DESC LIMIT 100`)
		if err != nil {
			common.Error(w, 500, err.Error())
			return
		}
		defer rows.Close()
		items := []map[string]any{}
		for rows.Next() {
			var id, title, fileName, fileType, status, summary, created string
			var size int64
			var tags []string
			if rows.Scan(&id, &title, &fileName, &fileType, &size, &status, &summary, &tags, &created) == nil {
				items = append(items, map[string]any{"id": id, "title": title, "file_name": fileName, "file_type": fileType, "file_size": size, "status": status, "summary": summary, "tags": tags, "created_at": created})
			}
		}
		common.JSON(w, 200, items)
	}
}

func adminUsers(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `SELECT id,email,COALESCE(full_name,''),created_at FROM users ORDER BY created_at DESC`)
		if err != nil {
			common.Error(w, 500, err.Error())
			return
		}
		defer rows.Close()
		items := []map[string]any{}
		for rows.Next() {
			var id, email, name, created string
			_ = rows.Scan(&id, &email, &name, &created)
			items = append(items, map[string]any{"id": id, "email": email, "full_name": name, "created_at": created})
		}
		common.JSON(w, 200, items)
	}
}

func aiRequests(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := pool.Query(r.Context(), `SELECT id,request_type,status,tokens_used,created_at FROM ai_requests ORDER BY created_at DESC LIMIT 100`)
		if err != nil {
			common.Error(w, 500, err.Error())
			return
		}
		defer rows.Close()
		items := []map[string]any{}
		for rows.Next() {
			var id, requestType, status, created string
			var tokens int
			_ = rows.Scan(&id, &requestType, &status, &tokens, &created)
			items = append(items, map[string]any{"id": id, "request_type": requestType, "status": status, "tokens_used": tokens, "created_at": created})
		}
		common.JSON(w, 200, items)
	}
}

func swagger(w http.ResponseWriter, r *http.Request) {
	common.JSON(w, 200, map[string]any{
		"openapi": "3.0.0",
		"info":    map[string]string{"title": "DocuMind AI API", "version": "0.1.0"},
		"paths": map[string]any{
			"/api/auth/register":    map[string]any{"post": map[string]string{"summary": "Register user"}},
			"/api/auth/login":       map[string]any{"post": map[string]string{"summary": "Login user"}},
			"/api/documents/upload": map[string]any{"post": map[string]string{"summary": "Upload document"}},
			"/api/search":           map[string]any{"post": map[string]string{"summary": "Semantic search"}},
		},
	})
}
