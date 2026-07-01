package service

import (
	"financial-system/backend/internal/config"
	"financial-system/backend/internal/pkg/idempotency"
	"financial-system/backend/internal/repository"

	"github.com/redis/go-redis/v9"
)

type Container struct {
	Config      config.Config
	Store       *repository.Store
	Auth        *AuthService
	Audit       *AuditService
	Risk        *RiskService
	Accounting  *AccountingService
	Admin       *AdminService
	Idempotency *idempotency.Manager
}

func NewContainer(cfg config.Config, store *repository.Store, redis *redis.Client) *Container {
	audit := NewAuditService(store)
	risk := NewRiskService(store, audit)
	idem := idempotency.New(redis)
	return &Container{
		Config:      cfg,
		Store:       store,
		Auth:        NewAuthService(cfg, store, audit),
		Audit:       audit,
		Risk:        risk,
		Accounting:  NewAccountingService(store, risk, audit, idem),
		Admin:       NewAdminService(store),
		Idempotency: idem,
	}
}
