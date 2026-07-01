package repository

import (
	"context"

	"financial-system/backend/internal/config"
	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/pkg/security"
	"gorm.io/gorm"
)

func AutoMigrateAndSeed(ctx context.Context, db *gorm.DB, cfg config.Config) error {
	if err := db.WithContext(ctx).AutoMigrate(
		&domain.User{},
		&domain.Role{},
		&domain.Permission{},
		&domain.Customer{},
		&domain.Account{},
		&domain.AccountBalance{},
		&domain.Transaction{},
		&domain.LedgerJournal{},
		&domain.LedgerEntry{},
		&domain.RiskRule{},
		&domain.AuditLog{},
		&domain.ReconciliationTask{},
	); err != nil {
		return err
	}

	permissions := []domain.Permission{
		{Code: "dashboard:view", Name: "查看仪表盘"},
		{Code: "account:write", Name: "账户资金操作"},
		{Code: "account:read", Name: "账户查询"},
		{Code: "audit:read", Name: "审计查询"},
		{Code: "risk:write", Name: "风控管理"},
	}
	for _, p := range permissions {
		if err := db.WithContext(ctx).Where("code = ?", p.Code).FirstOrCreate(&p).Error; err != nil {
			return err
		}
	}

	roles := []domain.Role{
		{Code: domain.RoleAdmin, Name: "系统管理员"},
		{Code: domain.RoleFinanceOperator, Name: "财务操作员"},
		{Code: domain.RoleAuditor, Name: "审计员"},
	}
	for _, role := range roles {
		if err := db.WithContext(ctx).Where("code = ?", role.Code).FirstOrCreate(&role).Error; err != nil {
			return err
		}
	}

	var adminRole domain.Role
	if err := db.WithContext(ctx).Where("code = ?", domain.RoleAdmin).First(&adminRole).Error; err != nil {
		return err
	}
	var allPermissions []domain.Permission
	if err := db.WithContext(ctx).Find(&allPermissions).Error; err != nil {
		return err
	}
	if err := db.WithContext(ctx).Model(&adminRole).Association("Permissions").Replace(allPermissions); err != nil {
		return err
	}

	hash, err := security.HashPassword(cfg.AdminPassword)
	if err != nil {
		return err
	}
	admin := domain.User{Name: "系统管理员", Email: cfg.AdminEmail, PasswordHash: hash, Status: "active"}
	if err := db.WithContext(ctx).Where("email = ?", cfg.AdminEmail).FirstOrCreate(&admin).Error; err != nil {
		return err
	}
	return db.WithContext(ctx).Model(&admin).Association("Roles").Replace(&adminRole)
}
