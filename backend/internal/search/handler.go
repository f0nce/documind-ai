package search

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"documind-ai/backend/internal/common"
	"documind-ai/backend/internal/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	AIWorkerURL string
	DB          *pgxpool.Pool
}

var aiClient = &http.Client{Timeout: 2 * time.Minute}

func (h Handler) Search(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query string `json:"query"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil || req.Query == "" {
		common.Error(w, 400, "query is required")
		return
	}
	rows, err := h.DB.Query(r.Context(), `SELECT workspace_id FROM workspace_members WHERE user_id=$1`, middleware.UserID(r))
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	defer rows.Close()
	workspaceIDs := []string{}
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			workspaceIDs = append(workspaceIDs, id)
		}
	}
	body, _ := json.Marshal(map[string]any{"query": req.Query, "workspace_ids": workspaceIDs})
	resp, err := aiClient.Post(h.AIWorkerURL+"/rag/search", "application/json", bytes.NewReader(body))
	if err != nil {
		common.Error(w, 502, err.Error())
		return
	}
	defer resp.Body.Close()
	var payload any
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	common.JSON(w, resp.StatusCode, payload)
}
