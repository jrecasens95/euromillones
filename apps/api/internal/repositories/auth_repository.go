package repositories

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"strings"
	"time"

	"euromillones/internal/models"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("credenciales inválidas")

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) EnsureAdmin(email string, password string) error {
	if email == "" || len(password) < 12 {
		return errors.New("ADMIN_EMAIL y ADMIN_PASSWORD (mínimo 12 caracteres) son obligatorios")
	}
	email = strings.ToLower(strings.TrimSpace(email))
	var userID uint
	var currentHash string
	err := r.db.QueryRow(`SELECT id, password_hash FROM users WHERE email = $1`, email).Scan(&userID, &currentHash)
	userMissing := errors.Is(err, sql.ErrNoRows)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil && bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(password)) == nil {
		_, err = r.db.Exec(`UPDATE users SET role = 'admin' WHERE id = $1`, userID)
		return err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if userMissing {
		_, err = r.db.Exec(`
			INSERT INTO users (email, password_hash, role) VALUES ($1, $2, 'admin')
			ON CONFLICT (email) DO UPDATE SET role = 'admin'`, email, string(hash))
		return err
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE users SET password_hash = $2, role = 'admin', updated_at = NOW() WHERE id = $1`, userID, string(hash)); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM sessions WHERE user_id = $1`, userID); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *AuthRepository) Authenticate(email string, password string) (models.User, error) {
	var user models.User
	var hash string
	err := r.db.QueryRow(`SELECT id, email, role, created_at, password_hash FROM users WHERE email = $1`, strings.ToLower(strings.TrimSpace(email))).Scan(
		&user.ID, &user.Email, &user.Role, &user.CreatedAt, &hash,
	)
	if errors.Is(err, sql.ErrNoRows) || err == nil && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return models.User{}, ErrInvalidCredentials
	}
	return user, err
}

func (r *AuthRepository) CreateSession(token string, userID uint, expiresAt time.Time) error {
	hash := sha256.Sum256([]byte(token))
	_, err := r.db.Exec(`
		WITH deleted AS (DELETE FROM sessions WHERE expires_at <= NOW())
		INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3)`, hash[:], userID, expiresAt)
	return err
}

func (r *AuthRepository) UserBySession(token string) (models.User, error) {
	hash := sha256.Sum256([]byte(token))
	var user models.User
	err := r.db.QueryRow(`
		SELECT users.id, users.email, users.role, users.created_at
		FROM sessions JOIN users ON users.id = sessions.user_id
		WHERE sessions.token_hash = $1 AND sessions.expires_at > NOW()`, hash[:],
	).Scan(&user.ID, &user.Email, &user.Role, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrInvalidCredentials
	}
	return user, err
}

func (r *AuthRepository) DeleteSession(token string) error {
	hash := sha256.Sum256([]byte(token))
	_, err := r.db.Exec(`DELETE FROM sessions WHERE token_hash = $1`, hash[:])
	return err
}
