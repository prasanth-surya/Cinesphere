package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const sessionTTL = 30 * 24 * time.Hour

var (
	ErrEmailTaken   = errors.New("email already registered")
	ErrBadLogin     = errors.New("wrong email or password")
	ErrNoSession    = errors.New("no session")
	ErrWeakPassword = errors.New("password must be at least 8 characters")
	ErrUseGoogle    = errors.New("this account signs in with Google")
)

type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type Service struct {
	db     *pgxpool.Pool
	google *Google
}

func New(db *pgxpool.Pool) *Service {
	return &Service{db: db}
}

func (s *Service) Register(ctx context.Context, email, name, password string) (User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	if len(password) < 8 {
		return User{}, "", ErrWeakPassword
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, "", err
	}
	var u User
	err = s.db.QueryRow(ctx,
		`insert into users (email, name, password_hash) values ($1, $2, $3)
		 returning id, email, name, created_at`,
		email, name, string(hash)).Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return User{}, "", ErrEmailTaken
		}
		return User{}, "", err
	}
	token, err := s.startSession(ctx, u.ID)
	return u, token, err
}

func (s *Service) Login(ctx context.Context, email, password string) (User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var u User
	var hash string
	err := s.db.QueryRow(ctx,
		`select id, email, name, created_at, password_hash from users where email = $1`, email).
		Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", ErrBadLogin
	}
	if err != nil {
		return User{}, "", err
	}
	if hash == "" {
		return User{}, "", ErrUseGoogle
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return User{}, "", ErrBadLogin
	}
	token, err := s.startSession(ctx, u.ID)
	return u, token, err
}

func (s *Service) Logout(ctx context.Context, token string) error {
	_, err := s.db.Exec(ctx, `delete from sessions where token = $1`, token)
	return err
}

func (s *Service) UserByToken(ctx context.Context, token string) (User, error) {
	var u User
	err := s.db.QueryRow(ctx,
		`select u.id, u.email, u.name, u.created_at
		 from sessions s join users u on u.id = s.user_id
		 where s.token = $1 and s.expires_at > now()`, token).
		Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNoSession
	}
	return u, err
}

func (s *Service) startSession(ctx context.Context, userID int64) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	_, err := s.db.Exec(ctx,
		`insert into sessions (token, user_id, expires_at) values ($1, $2, $3)`,
		token, userID, time.Now().Add(sessionTTL))
	return token, err
}

func (s *Service) Rename(ctx context.Context, userID int64, name string) (User, error) {
	var u User
	err := s.db.QueryRow(ctx, `update users set name = $2 where id = $1 returning id, email, name, created_at`, userID, strings.TrimSpace(name)).
		Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt)
	return u, err
}

// DeleteAccount removes the person and, through the foreign keys, everything
// they wrote.
func (s *Service) DeleteAccount(ctx context.Context, userID int64, password string) error {
	var hash string
	if err := s.db.QueryRow(ctx, `select password_hash from users where id = $1`, userID).Scan(&hash); err != nil {
		return err
	}
	if hash != "" && bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return ErrBadLogin
	}
	_, err := s.db.Exec(ctx, `delete from users where id = $1`, userID)
	return err
}
