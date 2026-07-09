package workspaces

import (
	"encoding/json"
	"net/http"
	"strings"

	"documind-ai/backend/internal/authorization"
	"documind-ai/backend/internal/common"
	"documind-ai/backend/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB    *pgxpool.Pool
	Authz authorization.Service
}

func (h Handler) Invite(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "id")
	role, err := h.Authz.WorkspaceRole(r.Context(), middleware.UserID(r), workspaceID)
	if err != nil || !authorization.CanManage(role) {
		common.Error(w, http.StatusForbidden, "workspace management access denied")
		return
	}
	var req struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		common.Error(w, http.StatusBadRequest, "invalid request")
		return
	}
	if req.Role == "" {
		req.Role = "member"
	}
	if req.Role != "admin" && req.Role != "member" && req.Role != "viewer" {
		common.Error(w, http.StatusBadRequest, "invalid role")
		return
	}
	var userID string
	if err = h.DB.QueryRow(r.Context(), `SELECT id FROM users WHERE email=$1`, strings.ToLower(strings.TrimSpace(req.Email))).Scan(&userID); err != nil {
		common.Error(w, http.StatusNotFound, "registered user not found")
		return
	}
	_, err = h.DB.Exec(r.Context(), `INSERT INTO workspace_members(workspace_id,user_id,role) VALUES($1,$2,$3) ON CONFLICT(workspace_id,user_id) DO UPDATE SET role=EXCLUDED.role WHERE workspace_members.role <> 'owner'`, workspaceID, userID, req.Role)
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	_, _ = h.DB.Exec(r.Context(), `INSERT INTO activity_logs(workspace_id,user_id,action,metadata) VALUES($1,$2,'workspace.member_added',jsonb_build_object('member_user_id',$3::text,'role',$4::text))`, workspaceID, middleware.UserID(r), userID, req.Role)
	common.JSON(w, http.StatusCreated, map[string]string{"status": "member added"})
}

func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Name == "" {
		common.Error(w, http.StatusBadRequest, "workspace name is required")
		return
	}
	userID := middleware.UserID(r)
	tx, err := h.DB.Begin(r.Context())
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	defer tx.Rollback(r.Context())
	var id string
	err = tx.QueryRow(r.Context(), `INSERT INTO workspaces(name,owner_id) VALUES($1,$2) RETURNING id`, req.Name, userID).Scan(&id)
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO workspace_members(workspace_id,user_id,role) VALUES($1,$2,'owner')`, id, userID)
	}
	if err == nil {
		_, err = tx.Exec(r.Context(), `INSERT INTO activity_logs(workspace_id,user_id,action,metadata) VALUES($1,$2,'workspace.created',jsonb_build_object('name',$3::text))`, id, userID, req.Name)
	}
	if err == nil {
		err = tx.Commit(r.Context())
	}
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	common.JSON(w, 201, map[string]string{"id": id, "name": req.Name})
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `SELECT w.id,w.name,wm.role,w.created_at FROM workspaces w JOIN workspace_members wm ON wm.workspace_id=w.id WHERE wm.user_id=$1 ORDER BY w.created_at DESC`, middleware.UserID(r))
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, name, role, created string
		_ = rows.Scan(&id, &name, &role, &created)
		items = append(items, map[string]any{"id": id, "name": name, "role": role, "created_at": created})
	}
	common.JSON(w, 200, items)
}

func (h Handler) Members(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := h.Authz.WorkspaceRole(r.Context(), middleware.UserID(r), id); err != nil {
		common.Error(w, http.StatusForbidden, "workspace access denied")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT wm.id,u.email,COALESCE(u.full_name,''),wm.role,wm.created_at FROM workspace_members wm JOIN users u ON u.id=wm.user_id WHERE wm.workspace_id=$1`, id)
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var memberID, email, fullName, role, created string
		_ = rows.Scan(&memberID, &email, &fullName, &role, &created)
		items = append(items, map[string]any{"id": memberID, "email": email, "full_name": fullName, "role": role, "created_at": created})
	}
	common.JSON(w, 200, items)
}

func (h Handler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "id")
	role, err := h.Authz.WorkspaceRole(r.Context(), middleware.UserID(r), workspaceID)
	if err != nil || !authorization.CanManage(role) {
		common.Error(w, http.StatusForbidden, "workspace management access denied")
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Role != "admin" && req.Role != "member" && req.Role != "viewer" {
		common.Error(w, http.StatusBadRequest, "invalid role")
		return
	}
	_, err = h.DB.Exec(r.Context(), `UPDATE workspace_members SET role=$1 WHERE id=$2 AND workspace_id=$3 AND role <> 'owner'`, req.Role, chi.URLParam(r, "memberId"), workspaceID)
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	common.JSON(w, 200, map[string]string{"status": "updated"})
}

func (h Handler) DeleteMember(w http.ResponseWriter, r *http.Request) {
	workspaceID := chi.URLParam(r, "id")
	role, err := h.Authz.WorkspaceRole(r.Context(), middleware.UserID(r), workspaceID)
	if err != nil || !authorization.CanManage(role) {
		common.Error(w, http.StatusForbidden, "workspace management access denied")
		return
	}
	_, err = h.DB.Exec(r.Context(), `DELETE FROM workspace_members WHERE id=$1 AND workspace_id=$2 AND role <> 'owner'`, chi.URLParam(r, "memberId"), workspaceID)
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	common.JSON(w, 200, map[string]string{"status": "deleted"})
}
