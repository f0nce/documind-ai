package authorization

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrForbidden = errors.New("workspace access denied")

type Service struct{ DB *pgxpool.Pool }

func (s Service) WorkspaceRole(ctx context.Context, userID, workspaceID string) (string, error) {
	var role string
	err := s.DB.QueryRow(ctx, `SELECT role FROM workspace_members WHERE workspace_id=$1 AND user_id=$2`, workspaceID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrForbidden
	}
	return role, err
}

func (s Service) DocumentRole(ctx context.Context, userID, documentID string) (string, error) {
	var role string
	err := s.DB.QueryRow(ctx, `SELECT wm.role FROM documents d JOIN workspace_members wm ON wm.workspace_id=d.workspace_id WHERE d.id=$1 AND wm.user_id=$2`, documentID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrForbidden
	}
	return role, err
}

func CanWrite(role string) bool  { return role == "owner" || role == "admin" || role == "member" }
func CanManage(role string) bool { return role == "owner" || role == "admin" }
