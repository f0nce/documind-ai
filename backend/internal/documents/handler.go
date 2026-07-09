package documents

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"documind-ai/backend/internal/authorization"
	"documind-ai/backend/internal/common"
	"documind-ai/backend/internal/middleware"
	"documind-ai/backend/internal/queue"
	"documind-ai/backend/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handler struct {
	DB    *pgxpool.Pool
	Store *storage.Store
	Queue *queue.Publisher
	Authz authorization.Service
}

type UploadEvent struct {
	Event       string `json:"event"`
	DocumentID  string `json:"document_id"`
	WorkspaceID string `json:"workspace_id"`
	UserID      string `json:"user_id"`
	StoragePath string `json:"storage_path"`
	FileType    string `json:"file_type"`
}

func (h Handler) Upload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		common.Error(w, 400, "invalid multipart request")
		return
	}
	workspaceID := r.FormValue("workspace_id")
	file, header, err := r.FormFile("file")
	if err != nil || workspaceID == "" {
		common.Error(w, 400, "workspace_id and file are required")
		return
	}
	defer file.Close()
	if header.Size <= 0 || header.Size > 32<<20 {
		common.Error(w, http.StatusBadRequest, "file must be between 1 byte and 32 MB")
		return
	}
	role, err := h.Authz.WorkspaceRole(r.Context(), middleware.UserID(r), workspaceID)
	if err != nil || !authorization.CanWrite(role) {
		common.Error(w, http.StatusForbidden, "workspace write access denied")
		return
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(header.Filename)), ".")
	if ext == "text" {
		ext = "txt"
	}
	if ext != "pdf" && ext != "docx" && ext != "txt" {
		common.Error(w, 400, "only pdf, docx, and txt files are supported")
		return
	}
	contentType, err := validateContent(file, ext)
	if err != nil {
		common.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	id := uuid.NewString()
	fileName := filepath.Base(header.Filename)
	path := workspaceID + "/" + id + "/" + fileName
	if err := h.Store.Put(r.Context(), path, contentType, file, header.Size); err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	userID := middleware.UserID(r)
	_, err = h.DB.Exec(r.Context(), `INSERT INTO documents(id,workspace_id,user_id,title,file_name,file_type,file_size,storage_path,status) VALUES($1,$2,$3,$4,$5,$6,$7,$8,'processing')`, id, workspaceID, userID, strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename)), header.Filename, ext, header.Size, path)
	if err != nil {
		_ = h.Store.Remove(r.Context(), path)
		common.Error(w, 500, err.Error())
		return
	}
	event := UploadEvent{Event: "document.uploaded", DocumentID: id, WorkspaceID: workspaceID, UserID: userID, StoragePath: path, FileType: ext}
	if err := h.Queue.Publish("document.uploaded", event); err != nil {
		_, _ = h.DB.Exec(r.Context(), `UPDATE documents SET status='failed', updated_at=now() WHERE id=$1`, id)
		common.Error(w, 500, err.Error())
		return
	}
	common.JSON(w, 201, map[string]string{"id": id, "status": "processing"})
}

func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(r.Context(), `SELECT d.id,d.title,d.file_name,d.file_type,d.file_size,d.status,COALESCE(d.summary,''),d.tags,d.created_at FROM documents d JOIN workspace_members wm ON wm.workspace_id=d.workspace_id WHERE wm.user_id=$1 ORDER BY d.created_at DESC LIMIT 100`, middleware.UserID(r))
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	defer rows.Close()
	items := []map[string]any{}
	for rows.Next() {
		var id, title, fileName, fileType, status, summary string
		var created time.Time
		var size int64
		var tags []string
		if err := rows.Scan(&id, &title, &fileName, &fileType, &size, &status, &summary, &tags, &created); err != nil {
			common.Error(w, 500, err.Error())
			return
		}
		items = append(items, map[string]any{"id": id, "title": title, "file_name": fileName, "file_type": fileType, "file_size": size, "status": status, "summary": summary, "tags": tags, "created_at": created})
	}
	common.JSON(w, 200, items)
}

func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	var doc = map[string]any{}
	row := h.DB.QueryRow(r.Context(), `SELECT d.id,d.title,d.file_name,d.file_type,d.file_size,d.status,COALESCE(d.summary,''),COALESCE(d.extracted_text,''),d.tags,d.created_at,d.updated_at FROM documents d JOIN workspace_members wm ON wm.workspace_id=d.workspace_id WHERE d.id=$1 AND wm.user_id=$2`, chi.URLParam(r, "id"), middleware.UserID(r))
	var id, title, fileName, fileType, status, summary, extracted string
	var created, updated time.Time
	var size int64
	var tags []string
	if err := row.Scan(&id, &title, &fileName, &fileType, &size, &status, &summary, &extracted, &tags, &created, &updated); err != nil {
		common.Error(w, 404, "document not found")
		return
	}
	doc["id"], doc["title"], doc["file_name"], doc["file_type"], doc["file_size"], doc["status"] = id, title, fileName, fileType, size, status
	doc["summary"], doc["extracted_text"], doc["tags"], doc["created_at"], doc["updated_at"] = summary, extracted, tags, created, updated
	common.JSON(w, 200, doc)
}

func (h Handler) Patch(w http.ResponseWriter, r *http.Request) {
	role, err := h.Authz.DocumentRole(r.Context(), middleware.UserID(r), chi.URLParam(r, "id"))
	if err != nil || !authorization.CanWrite(role) {
		common.Error(w, http.StatusForbidden, "document write access denied")
		return
	}
	var req struct {
		Title string   `json:"title"`
		Tags  []string `json:"tags"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	_, err = h.DB.Exec(r.Context(), `UPDATE documents SET title=COALESCE(NULLIF($1,''),title), tags=$2, updated_at=now() WHERE id=$3`, req.Title, req.Tags, chi.URLParam(r, "id"))
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	common.JSON(w, 200, map[string]string{"status": "updated"})
}

func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	role, err := h.Authz.DocumentRole(r.Context(), middleware.UserID(r), chi.URLParam(r, "id"))
	if err != nil || !authorization.CanWrite(role) {
		common.Error(w, http.StatusForbidden, "document write access denied")
		return
	}
	var storagePath string
	if err = h.DB.QueryRow(r.Context(), `SELECT storage_path FROM documents WHERE id=$1`, chi.URLParam(r, "id")).Scan(&storagePath); err != nil {
		common.Error(w, 404, "document not found")
		return
	}
	_, err = h.DB.Exec(r.Context(), `DELETE FROM documents WHERE id=$1`, chi.URLParam(r, "id"))
	if err != nil {
		common.Error(w, 500, err.Error())
		return
	}
	_ = h.Store.Remove(r.Context(), storagePath)
	common.JSON(w, 200, map[string]string{"status": "deleted"})
}

func validateContent(file io.ReadSeeker, ext string) (string, error) {
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return "", err
	}
	if _, err = file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	buffer = buffer[:n]
	switch ext {
	case "pdf":
		if !bytes.HasPrefix(buffer, []byte("%PDF-")) {
			return "", errors.New("invalid PDF signature")
		}
		return "application/pdf", nil
	case "docx":
		if !bytes.HasPrefix(buffer, []byte("PK\x03\x04")) {
			return "", errors.New("invalid DOCX signature")
		}
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document", nil
	default:
		if bytes.IndexByte(buffer, 0) >= 0 {
			return "", errors.New("TXT file contains binary data")
		}
		return "text/plain; charset=utf-8", nil
	}
}
