package auth

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	accessTTL  = time.Hour
	refreshTTL = 7 * 24 * time.Hour
)

type Role string

const (
	RoleCandidate Role = "candidate"
	RoleEmployer  Role = "employer"
)

type Service struct {
	pool      *pgxpool.Pool
	jwtSecret []byte
}

func New(pool *pgxpool.Pool) (*Service, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET is required")
	}
	return &Service{pool: pool, jwtSecret: []byte(secret)}, nil
}

type Claims struct {
	UserID string `json:"sub"`
	Role   Role   `json:"role"`
	jwt.RegisteredClaims
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

func (s *Service) Signup(ctx context.Context, email, password string, role Role) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO users (email, password_hash, role) VALUES ($1, $2, $3)`,
		email, string(hash), role,
	)
	return err
}

func (s *Service) Login(ctx context.Context, email, password string) (TokenPair, uuid.UUID, Role, error) {
	var userID uuid.UUID
	var hash, role string
	err := s.pool.QueryRow(ctx,
		`SELECT id, password_hash, role FROM users WHERE email = $1`,
		email,
	).Scan(&userID, &hash, &role)
	if err != nil {
		return TokenPair{}, uuid.Nil, "", err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return TokenPair{}, uuid.Nil, "", errors.New("invalid credentials")
	}
	tokens, err := s.issueTokens(ctx, userID, Role(role))
	return tokens, userID, Role(role), err
}

func (s *Service) issueTokens(ctx context.Context, userID uuid.UUID, role Role) (TokenPair, error) {
	access, err := s.signAccess(userID, role)
	if err != nil {
		return TokenPair{}, err
	}
	refreshID := uuid.New()
	expires := time.Now().Add(refreshTTL)
	_, err = s.pool.Exec(ctx,
		`INSERT INTO refresh_tokens (id, user_id, expires_at) VALUES ($1, $2, $3)`,
		refreshID, userID, expires,
	)
	if err != nil {
		return TokenPair{}, err
	}
	return TokenPair{
		AccessToken:  access,
		RefreshToken: refreshID.String(),
		ExpiresIn:    int(accessTTL.Seconds()),
	}, nil
}

func (s *Service) signAccess(userID uuid.UUID, role Role) (string, error) {
	claims := Claims{
		UserID: userID.String(),
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.jwtSecret)
}

func (s *Service) ParseAccess(token string) (Claims, error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return s.jwtSecret, nil
	})
	if err != nil {
		return Claims{}, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return Claims{}, errors.New("invalid token")
	}
	return *claims, nil
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	id, err := uuid.Parse(refreshToken)
	if err != nil {
		return TokenPair{}, errors.New("invalid refresh token")
	}
	var userID uuid.UUID
	var role string
	var expires time.Time
	var revoked *time.Time
	err = s.pool.QueryRow(ctx,
		`SELECT rt.user_id, u.role, rt.expires_at, rt.revoked_at
		 FROM refresh_tokens rt
		 JOIN users u ON u.id = rt.user_id
		 WHERE rt.id = $1`,
		id,
	).Scan(&userID, &role, &expires, &revoked)
	if err != nil {
		return TokenPair{}, errors.New("invalid refresh token")
	}
	if revoked != nil || time.Now().After(expires) {
		return TokenPair{}, errors.New("invalid refresh token")
	}
	_, _ = s.pool.Exec(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = $1`, id)
	return s.issueTokens(ctx, userID, Role(role))
}

func (s *Service) Logout(ctx context.Context, userID uuid.UUID) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`,
		userID,
	)
	return err
}
