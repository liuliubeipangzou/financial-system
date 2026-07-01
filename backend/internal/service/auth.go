package service

import (
	"context"

	"financial-system/backend/internal/config"
	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/pkg/apperror"
	"financial-system/backend/internal/pkg/security"
	"financial-system/backend/internal/repository"
)

type AuthService struct {
	cfg   config.Config
	store *repository.Store
	audit *AuditService
}

type LoginResult struct {
	Token string      `json:"token"`
	User  domain.User `json:"user"`
	Roles []string    `json:"roles"`
}

func NewAuthService(cfg config.Config, store *repository.Store, audit *AuditService) *AuthService {
	return &AuthService{cfg: cfg, store: store, audit: audit}
}

func (s *AuthService) Login(ctx context.Context, email string, password string, ip string, userAgent string) (*LoginResult, error) {
	var user domain.User
	if err := s.store.WithContext(ctx).Preload("Roles").Where("email = ? AND status = ?", email, "active").First(&user).Error; err != nil {
		return nil, apperror.ErrUnauthorized
	}
	if !security.CheckPassword(user.PasswordHash, password) {
		return nil, apperror.ErrUnauthorized
	}
	roles := make([]string, 0, len(user.Roles))
	for _, role := range user.Roles {
		roles = append(roles, role.Code)
	}
	token, err := security.SignJWT(s.cfg.JWTSecret, user.ID, user.Email, roles)
	if err != nil {
		return nil, err
	}
	s.audit.Record(ctx, AuditEvent{
		ActorID:    &user.ID,
		Action:     domain.AuditLogin,
		Resource:   "auth",
		ResourceID: user.Email,
		IP:         ip,
		UserAgent:  userAgent,
		Detail:     map[string]any{"email": user.Email},
	})
	return &LoginResult{Token: token, User: user, Roles: roles}, nil
}

func (s *AuthService) Me(ctx context.Context, userID uint64) (*domain.User, error) {
	var user domain.User
	if err := s.store.WithContext(ctx).Preload("Roles.Permissions").First(&user, userID).Error; err != nil {
		return nil, apperror.ErrUnauthorized
	}
	return &user, nil
}
