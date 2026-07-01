package service

import (
	"context"

	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/pkg/apperror"
	"financial-system/backend/internal/repository"
)

type AdminService struct {
	store *repository.Store
}

func NewAdminService(store *repository.Store) *AdminService {
	return &AdminService{store: store}
}

func (s *AdminService) Dashboard(ctx context.Context) (map[string]any, error) {
	var customers int64
	var accounts int64
	var transactions int64
	var audits int64
	if err := s.store.WithContext(ctx).Model(&domain.Customer{}).Count(&customers).Error; err != nil {
		return nil, err
	}
	if err := s.store.WithContext(ctx).Model(&domain.Account{}).Count(&accounts).Error; err != nil {
		return nil, err
	}
	if err := s.store.WithContext(ctx).Model(&domain.Transaction{}).Count(&transactions).Error; err != nil {
		return nil, err
	}
	if err := s.store.WithContext(ctx).Model(&domain.AuditLog{}).Count(&audits).Error; err != nil {
		return nil, err
	}
	return map[string]any{
		"customers":    customers,
		"accounts":     accounts,
		"transactions": transactions,
		"audit_logs":   audits,
	}, nil
}

func (s *AdminService) CreateCustomer(ctx context.Context, customer *domain.Customer) error {
	return s.store.WithContext(ctx).Create(customer).Error
}

func (s *AdminService) CreateAccount(ctx context.Context, account *domain.Account, currency string) error {
	return s.store.Transaction(ctx, func(tx *repository.Store) error {
		if account.CustomerID == 0 || account.Name == "" || currency == "" {
			return apperror.ErrInvalidInput
		}
		if account.AccountNo == "" {
			account.AccountNo = nextNo("ACC")
		}
		account.Status = domain.AccountStatusActive
		if err := tx.WithContext(ctx).Create(account).Error; err != nil {
			return err
		}
		return tx.WithContext(ctx).Create(&domain.AccountBalance{AccountID: account.ID, Currency: currency}).Error
	})
}

func (s *AdminService) ListCustomers(ctx context.Context, page int, size int) ([]domain.Customer, int64, error) {
	var items []domain.Customer
	var total int64
	db := s.store.WithContext(ctx).Model(&domain.Customer{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Scopes(repository.Paginate(page, size)).Order("id desc").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *AdminService) ListAccounts(ctx context.Context, page int, size int) ([]domain.Account, int64, error) {
	var items []domain.Account
	var total int64
	db := s.store.WithContext(ctx).Model(&domain.Account{}).Preload("Customer").Preload("Balances")
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Scopes(repository.Paginate(page, size)).Order("id desc").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *AdminService) ListTransactions(ctx context.Context, page int, size int) ([]domain.Transaction, int64, error) {
	var items []domain.Transaction
	var total int64
	db := s.store.WithContext(ctx).Model(&domain.Transaction{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Scopes(repository.Paginate(page, size)).Order("id desc").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *AdminService) ListLedgerEntries(ctx context.Context, page int, size int) ([]domain.LedgerEntry, int64, error) {
	var items []domain.LedgerEntry
	var total int64
	db := s.store.WithContext(ctx).Model(&domain.LedgerEntry{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Scopes(repository.Paginate(page, size)).Order("id desc").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *AdminService) ListAuditLogs(ctx context.Context, page int, size int) ([]domain.AuditLog, int64, error) {
	var items []domain.AuditLog
	var total int64
	db := s.store.WithContext(ctx).Model(&domain.AuditLog{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Scopes(repository.Paginate(page, size)).Order("id desc").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *AdminService) ListRiskRules(ctx context.Context) ([]domain.RiskRule, error) {
	var items []domain.RiskRule
	return items, s.store.WithContext(ctx).Order("id desc").Find(&items).Error
}

func (s *AdminService) SaveRiskRule(ctx context.Context, rule *domain.RiskRule) error {
	return s.store.WithContext(ctx).Create(rule).Error
}

func (s *AdminService) ListReconciliationTasks(ctx context.Context, page int, size int) ([]domain.ReconciliationTask, int64, error) {
	var items []domain.ReconciliationTask
	var total int64
	db := s.store.WithContext(ctx).Model(&domain.ReconciliationTask{})
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := db.Scopes(repository.Paginate(page, size)).Order("id desc").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
