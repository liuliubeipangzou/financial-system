package repository

import (
	"context"

	"financial-system/backend/internal/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Store struct {
	DB *gorm.DB
}

func NewStore(db *gorm.DB) *Store {
	return &Store{DB: db}
}

func (s *Store) Transaction(ctx context.Context, fn func(tx *Store) error) error {
	return s.DB.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		return fn(&Store{DB: db})
	})
}

func (s *Store) WithContext(ctx context.Context) *gorm.DB {
	return s.DB.WithContext(ctx)
}

func (s *Store) LockBalance(ctx context.Context, accountID uint64, currency string) (*domain.AccountBalance, error) {
	var balance domain.AccountBalance
	err := s.DB.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("account_id = ? AND currency = ?", accountID, currency).
		First(&balance).Error
	return &balance, err
}

func Paginate(page int, size int) func(*gorm.DB) *gorm.DB {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset((page - 1) * size).Limit(size)
	}
}
