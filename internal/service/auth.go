package service

import (
	"context"
	"time"

	"github.com/baobei23/flash-sale-reservation-system-api/internal/auth"
	"github.com/baobei23/flash-sale-reservation-system-api/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo          repository.Repository
	authenticator auth.Authenticator
	config        AuthConfig
}

func NewAuthService(repo repository.Repository, authenticator auth.Authenticator, cfg AuthConfig) *AuthService {
	return &AuthService{
		repo:          repo,
		authenticator: authenticator,
		config:        cfg,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &repository.User{
		Email:    email,
		Password: hashedPassword,
	}

	return s.repo.User.Create(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.User.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword(user.Password, []byte(password)); err != nil {
		return "", repository.ErrNotFound
	}

	claims := jwt.MapClaims{
		"sub":        user.ID,
		"role":       user.Role.Name,
		"role_level": user.Role.Level,
		"exp":        time.Now().Add(s.config.Exp).Unix(),
		"iat":        time.Now().Unix(),
		"nbf":        time.Now().Unix(),
		"iss":        s.config.Iss,
		"aud":        s.config.Iss,
	}

	return s.authenticator.GenerateToken(claims)
}
