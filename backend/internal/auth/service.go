package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	DB         *pgxpool.Pool
	Secret     []byte
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type User struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

func (s Service) Register(ctx context.Context, email, password, fullName string) (User, string, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)
	if _, err := mail.ParseAddress(email); err != nil {
		return User{}, "", "", errors.New("valid email is required")
	}
	if len(password) < 8 {
		return User{}, "", "", errors.New("password must be at least 8 characters")
	}
	if len(fullName) < 2 {
		return User{}, "", "", errors.New("full name is required")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, "", "", err
	}
	var user User
	err = s.DB.QueryRow(ctx, `INSERT INTO users(email,password_hash,full_name) VALUES($1,$2,$3) RETURNING id,email,COALESCE(full_name,'')`, email, string(hash), fullName).Scan(&user.ID, &user.Email, &user.FullName)
	if err != nil {
		return User{}, "", "", err
	}
	access, refresh, err := s.Tokens(ctx, user.ID, user.Email)
	return user, access, refresh, err
}

func (s Service) Login(ctx context.Context, email, password string) (User, string, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var user User
	var hash string
	err := s.DB.QueryRow(ctx, `SELECT id,email,COALESCE(full_name,''),password_hash FROM users WHERE email=$1`, email).Scan(&user.ID, &user.Email, &user.FullName, &hash)
	if err != nil {
		return User{}, "", "", errors.New("invalid credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return User{}, "", "", errors.New("invalid credentials")
	}
	access, refresh, err := s.Tokens(ctx, user.ID, user.Email)
	return user, access, refresh, err
}

func (s Service) Tokens(ctx context.Context, userID, email string) (string, string, error) {
	access, err := s.Token(userID, email)
	if err != nil {
		return "", "", err
	}
	raw := make([]byte, 32)
	if _, err = rand.Read(raw); err != nil {
		return "", "", err
	}
	refresh := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(refresh))
	_, err = s.DB.Exec(ctx, `INSERT INTO refresh_tokens(user_id,token_hash,expires_at) VALUES($1,$2,$3)`, userID, hash[:], time.Now().Add(s.RefreshTTL))
	return access, refresh, err
}

func (s Service) Refresh(ctx context.Context, refresh string) (string, string, error) {
	hash := sha256.Sum256([]byte(refresh))
	var tokenID, userID, email string
	err := s.DB.QueryRow(ctx, `SELECT rt.id,rt.user_id,u.email FROM refresh_tokens rt JOIN users u ON u.id=rt.user_id WHERE rt.token_hash=$1 AND rt.revoked_at IS NULL AND rt.expires_at>now()`, hash[:]).Scan(&tokenID, &userID, &email)
	if err != nil {
		return "", "", errors.New("invalid refresh token")
	}
	if _, err = s.DB.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=now() WHERE id=$1 AND revoked_at IS NULL`, tokenID); err != nil {
		return "", "", err
	}
	return s.Tokens(ctx, userID, email)
}

func (s Service) Logout(ctx context.Context, refresh string) error {
	hash := sha256.Sum256([]byte(refresh))
	_, err := s.DB.Exec(ctx, `UPDATE refresh_tokens SET revoked_at=now() WHERE token_hash=$1 AND revoked_at IS NULL`, hash[:])
	return err
}

func (s Service) Token(userID, email string) (string, error) {
	claims := jwt.MapClaims{
		"sub":   userID,
		"email": email,
		"exp":   time.Now().Add(s.AccessTTL).Unix(),
		"iat":   time.Now().Unix(),
		"jti":   uuid.NewString(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.Secret)
}
