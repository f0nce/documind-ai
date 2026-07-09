package chat

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"documind-ai/backend/internal/authorization"
	"documind-ai/backend/internal/common"
	"documind-ai/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB          *pgxpool.Pool
	AIWorkerURL string
	Authz       authorization.Service
}

var aiClient = &http.Client{Timeout: 3 * time.Minute}

func (h Handler) Ask(w http.ResponseWriter, r *http.Request) {
	documentID := chi.URLParam(r, "id")
	if _, err := h.Authz.DocumentRole(r.Context(), middleware.UserID(r), documentID); err != nil {
		common.Error(w, http.StatusForbidden, "document access denied")
		return
	}
	var req struct {
		Question string `json:"question"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Question == "" {
		common.Error(w, 400, "question is required")
		return
	}
	body, _ := json.Marshal(map[string]string{"document_id": documentID, "question": req.Question})
	resp, err := aiClient.Post(h.AIWorkerURL+"/rag/answer", "application/json", bytes.NewReader(body))
	if err != nil {
		common.Error(w, 502, err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		common.Error(w, http.StatusBadGateway, "AI worker request failed")
		return
	}
	var ai struct {
		Answer  string           `json:"answer"`
		Sources []map[string]any `json:"sources"`
	}
	if json.NewDecoder(resp.Body).Decode(&ai) != nil {
		common.Error(w, 502, "invalid AI worker response")
		return
	}
	var sessionID string
	userID := middleware.UserID(r)
	_ = h.DB.QueryRow(r.Context(), `INSERT INTO chat_sessions(document_id,user_id) VALUES($1,$2) RETURNING id`, documentID, userID).Scan(&sessionID)
	_, _ = h.DB.Exec(r.Context(), `INSERT INTO chat_messages(session_id,role,content) VALUES($1,'user',$2)`, sessionID, req.Question)
	sources, _ := json.Marshal(ai.Sources)
	_, _ = h.DB.Exec(r.Context(), `INSERT INTO chat_messages(session_id,role,content,sources) VALUES($1,'assistant',$2,$3)`, sessionID, ai.Answer, sources)
	common.JSON(w, 200, ai)
}

func (h Handler) Messages(w http.ResponseWriter, r *http.Request) {
	if _, err := h.Authz.DocumentRole(r.Context(), middleware.UserID(r), chi.URLParam(r, "id")); err != nil {
		common.Error(w, http.StatusForbidden, "document access denied")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT cm.role,cm.content,cm.sources,cm.created_at FROM chat_messages cm JOIN chat_sessions cs ON cs.id=cm.session_id WHERE cs.document_id=$1 ORDER BY cm.created_at ASC`, chi.URLParam(r, "id"))
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var role, content string
		var created time.Time
		var rawSources []byte
		sources := []map[string]any{}
		if err := rows.Scan(&role, &content, &rawSources, &created); err != nil {
			common.Error(w, 500, err.Error())
			return
		}
		if len(rawSources) > 0 {
			_ = json.Unmarshal(rawSources, &sources)
		}
		items = append(items, map[string]any{"role": role, "content": content, "sources": sources, "created_at": created})
	}
	common.JSON(w, 200, items)
}
