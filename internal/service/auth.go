package service

import (
	"context"
	"errors"
	"os"
	"regexp"
	"time"

	"projectjwt/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCreds = errors.New("invalid credentials")

type AuthService struct {
	repo      *repository.UserRepo
	jwtSecret []byte
}

func NewAuthService(repo *repository.UserRepo) *AuthService {
	return &AuthService{
		repo:      repo,
		jwtSecret: []byte(os.Getenv("JWT_SECRET")),
	}
}

var emailRe = regexp.MustCompile(`^[^@]+@[^@]+\.[^@]+$`)

func (s *AuthService) Register(ctx context.Context, email, password string) (int64, error) {
	if !emailRe.MatchString(email) {
		return 0, errors.New("invalid email")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return 0, err
	}

	return s.repo.Create(ctx, email, string(hash))
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	u, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return "", ErrInvalidCreds
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", ErrInvalidCreds
	}

	claims := jwt.MapClaims{
		"user_id": u.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.jwtSecret)
}

func (s *AuthService) ParseToken(tokenStr string) (int64, error) {
	t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		return s.jwtSecret, nil
	})
	if err != nil || !t.Valid {
		return 0, errors.New("invalid token")
	}

	claims := t.Claims.(jwt.MapClaims)
	return int64(claims["user_id"].(float64)), nil
}
