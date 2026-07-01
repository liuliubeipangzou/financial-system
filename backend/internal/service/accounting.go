package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/pkg/apperror"
	"financial-system/backend/internal/pkg/idempotency"
	"financial-system/backend/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AccountingService struct {
	store       *repository.Store
	risk        *RiskService
	audit       *AuditService
	idempotency *idempotency.Manager
}

type MoneyRequest struct {
	ActorID        *uint64 `json:"-"`
	AccountID      uint64  `json:"account_id" binding:"required"`
	Amount         int64   `json:"amount" binding:"required,gt=0"`
	Currency       string  `json:"currency" binding:"required,len=3"`
	Reason         string  `json:"reason" binding:"required"`
	IdempotencyKey string  `json:"-"`
}

type TransferRequest struct {
	ActorID        *uint64 `json:"-"`
	FromAccountID  uint64  `json:"from_account_id" binding:"required"`
	ToAccountID    uint64  `json:"to_account_id" binding:"required"`
	Amount         int64   `json:"amount" binding:"required,gt=0"`
	Currency       string  `json:"currency" binding:"required,len=3"`
	Reason         string  `json:"reason" binding:"required"`
	IdempotencyKey string  `json:"-"`
}

type FreezeRequest struct {
	ActorID   *uint64 `json:"-"`
	AccountID uint64  `json:"account_id" binding:"required"`
	Amount    int64   `json:"amount" binding:"required,gt=0"`
	Currency  string  `json:"currency" binding:"required,len=3"`
	Reason    string  `json:"reason" binding:"required"`
}

func NewAccountingService(store *repository.Store, risk *RiskService, audit *AuditService, idem *idempotency.Manager) *AccountingService {
	return &AccountingService{store: store, risk: risk, audit: audit, idempotency: idem}
}

func (s *AccountingService) Deposit(ctx context.Context, req MoneyRequest) (*domain.Transaction, error) {
	return s.singleSided(ctx, "deposit", req, func(balance *domain.AccountBalance) error {
		balance.AvailableAmount += req.Amount
		return nil
	}, []ledgerLine{{AccountID: req.AccountID, Direction: domain.EntryDebit}, {AccountID: req.AccountID, Direction: domain.EntryCredit}})
}

func (s *AccountingService) Withdraw(ctx context.Context, req MoneyRequest) (*domain.Transaction, error) {
	return s.singleSided(ctx, "withdraw", req, func(balance *domain.AccountBalance) error {
		if balance.AvailableAmount < req.Amount {
			return apperror.ErrInsufficientFund
		}
		balance.AvailableAmount -= req.Amount
		return nil
	}, []ledgerLine{{AccountID: req.AccountID, Direction: domain.EntryDebit}, {AccountID: req.AccountID, Direction: domain.EntryCredit}})
}

func (s *AccountingService) Transfer(ctx context.Context, req TransferRequest) (*domain.Transaction, error) {
	if req.FromAccountID == req.ToAccountID {
		return nil, apperror.ErrInvalidInput
	}
	if err := s.risk.Check(ctx, RiskInput{ActorID: req.ActorID, AccountID: req.FromAccountID, Amount: req.Amount, Currency: req.Currency, Type: "transfer"}); err != nil {
		return nil, err
	}
	unlock, err := s.idempotency.Lock(ctx, req.IdempotencyKey)
	if err != nil {
		if errors.Is(err, idempotency.ErrLocked) {
			return nil, apperror.ErrConflict
		}
		return nil, err
	}
	defer unlock()

	var result *domain.Transaction
	err = s.store.Transaction(ctx, func(tx *repository.Store) error {
		from, err := tx.LockBalance(ctx, req.FromAccountID, req.Currency)
		if err != nil {
			return err
		}
		to, err := getOrCreateBalance(ctx, tx, req.ToAccountID, req.Currency)
		if err != nil {
			return err
		}
		if from.AvailableAmount < req.Amount {
			return apperror.ErrInsufficientFund
		}
		from.AvailableAmount -= req.Amount
		from.Version++
		to.AvailableAmount += req.Amount
		to.Version++
		if err := tx.WithContext(ctx).Save(from).Error; err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Save(to).Error; err != nil {
			return err
		}
		trx := &domain.Transaction{
			TransactionNo:  nextNo("TRX"),
			Type:           "transfer",
			Status:         domain.TransactionSucceeded,
			FromAccountID:  &req.FromAccountID,
			ToAccountID:    &req.ToAccountID,
			Amount:         req.Amount,
			Currency:       req.Currency,
			IdempotencyKey: req.IdempotencyKey,
			Reason:         req.Reason,
		}
		if err := tx.WithContext(ctx).Create(trx).Error; err != nil {
			return err
		}
		if err := createJournal(ctx, tx, trx, req.Reason, []ledgerLine{
			{AccountID: req.FromAccountID, Direction: domain.EntryDebit},
			{AccountID: req.ToAccountID, Direction: domain.EntryCredit},
		}); err != nil {
			return err
		}
		result = trx
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.auditFunds(ctx, req.ActorID, "transfer", result.ID, req)
	return result, nil
}

func (s *AccountingService) Freeze(ctx context.Context, req FreezeRequest) (*domain.AccountBalance, error) {
	if err := s.risk.Check(ctx, RiskInput{ActorID: req.ActorID, AccountID: req.AccountID, Amount: req.Amount, Currency: req.Currency, Type: "freeze"}); err != nil {
		return nil, err
	}
	var result *domain.AccountBalance
	err := s.store.Transaction(ctx, func(tx *repository.Store) error {
		balance, err := tx.LockBalance(ctx, req.AccountID, req.Currency)
		if err != nil {
			return err
		}
		if balance.AvailableAmount < req.Amount {
			return apperror.ErrInsufficientFund
		}
		balance.AvailableAmount -= req.Amount
		balance.FrozenAmount += req.Amount
		balance.Version++
		if err := tx.WithContext(ctx).Save(balance).Error; err != nil {
			return err
		}
		result = balance
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.auditFunds(ctx, req.ActorID, "freeze", result.ID, req)
	return result, nil
}

func (s *AccountingService) Unfreeze(ctx context.Context, req FreezeRequest) (*domain.AccountBalance, error) {
	var result *domain.AccountBalance
	err := s.store.Transaction(ctx, func(tx *repository.Store) error {
		balance, err := tx.LockBalance(ctx, req.AccountID, req.Currency)
		if err != nil {
			return err
		}
		if balance.FrozenAmount < req.Amount {
			return apperror.ErrInsufficientFund
		}
		balance.FrozenAmount -= req.Amount
		balance.AvailableAmount += req.Amount
		balance.Version++
		if err := tx.WithContext(ctx).Save(balance).Error; err != nil {
			return err
		}
		result = balance
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.auditFunds(ctx, req.ActorID, "unfreeze", result.ID, req)
	return result, nil
}

func (s *AccountingService) singleSided(ctx context.Context, typ string, req MoneyRequest, mutate func(*domain.AccountBalance) error, lines []ledgerLine) (*domain.Transaction, error) {
	if err := s.risk.Check(ctx, RiskInput{ActorID: req.ActorID, AccountID: req.AccountID, Amount: req.Amount, Currency: req.Currency, Type: typ}); err != nil {
		return nil, err
	}
	unlock, err := s.idempotency.Lock(ctx, req.IdempotencyKey)
	if err != nil {
		if errors.Is(err, idempotency.ErrLocked) {
			return nil, apperror.ErrConflict
		}
		return nil, err
	}
	defer unlock()

	var result *domain.Transaction
	err = s.store.Transaction(ctx, func(tx *repository.Store) error {
		balance, err := getOrCreateBalance(ctx, tx, req.AccountID, req.Currency)
		if err != nil {
			return err
		}
		if err := mutate(balance); err != nil {
			return err
		}
		balance.Version++
		if err := tx.WithContext(ctx).Save(balance).Error; err != nil {
			return err
		}
		trx := &domain.Transaction{
			TransactionNo:  nextNo("TRX"),
			Type:           typ,
			Status:         domain.TransactionSucceeded,
			ToAccountID:    &req.AccountID,
			Amount:         req.Amount,
			Currency:       req.Currency,
			IdempotencyKey: req.IdempotencyKey,
			Reason:         req.Reason,
		}
		if typ == "withdraw" {
			trx.FromAccountID = &req.AccountID
			trx.ToAccountID = nil
		}
		if err := tx.WithContext(ctx).Create(trx).Error; err != nil {
			return err
		}
		if err := createJournal(ctx, tx, trx, req.Reason, lines); err != nil {
			return err
		}
		result = trx
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.auditFunds(ctx, req.ActorID, typ, result.ID, req)
	return result, nil
}

type ledgerLine struct {
	AccountID uint64
	Direction string
}

func createJournal(ctx context.Context, tx *repository.Store, trx *domain.Transaction, description string, lines []ledgerLine) error {
	if err := validateBalancedLines(trx.Amount, lines); err != nil {
		return err
	}
	journal := domain.LedgerJournal{
		TransactionID: trx.ID,
		JournalNo:     nextNo("JRN"),
		Description:   description,
	}
	if err := tx.WithContext(ctx).Create(&journal).Error; err != nil {
		return err
	}
	entries := make([]domain.LedgerEntry, 0, len(lines))
	for _, line := range lines {
		entries = append(entries, domain.LedgerEntry{
			JournalID: journal.ID,
			AccountID: line.AccountID,
			Direction: line.Direction,
			Amount:    trx.Amount,
			Currency:  trx.Currency,
			Memo:      trx.Type,
		})
	}
	return tx.WithContext(ctx).Create(&entries).Error
}

func validateBalancedLines(amount int64, lines []ledgerLine) error {
	if amount <= 0 || len(lines) < 2 {
		return apperror.ErrInvalidInput
	}
	var debit int64
	var credit int64
	for _, line := range lines {
		switch line.Direction {
		case domain.EntryDebit:
			debit += amount
		case domain.EntryCredit:
			credit += amount
		default:
			return apperror.ErrInvalidInput
		}
	}
	if debit != credit {
		return apperror.ErrInvalidInput
	}
	return nil
}

func getOrCreateBalance(ctx context.Context, tx *repository.Store, accountID uint64, currency string) (*domain.AccountBalance, error) {
	balance, err := tx.LockBalance(ctx, accountID, currency)
	if err == nil {
		return balance, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	balance = &domain.AccountBalance{AccountID: accountID, Currency: currency}
	if err := tx.WithContext(ctx).Create(balance).Error; err != nil {
		return nil, err
	}
	return tx.LockBalance(ctx, accountID, currency)
}

func (s *AccountingService) auditFunds(ctx context.Context, actorID *uint64, action string, resourceID uint64, detail any) {
	s.audit.Record(ctx, AuditEvent{
		ActorID:    actorID,
		Action:     domain.AuditFundsOperation,
		Resource:   action,
		ResourceID: fmt.Sprint(resourceID),
		Detail:     detail,
	})
}

func nextNo(prefix string) string {
	return fmt.Sprintf("%s%s%s", prefix, time.Now().UTC().Format("20060102150405"), uuid.NewString()[:8])
}
