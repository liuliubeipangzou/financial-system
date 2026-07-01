package service

import (
	"context"
	"fmt"

	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/pkg/apperror"
	"financial-system/backend/internal/repository"
)

type RiskService struct {
	store *repository.Store
	audit *AuditService
}

type RiskInput struct {
	ActorID   *uint64
	AccountID uint64
	Amount    int64
	Currency  string
	Type      string
}

func NewRiskService(store *repository.Store, audit *AuditService) *RiskService {
	return &RiskService{store: store, audit: audit}
}

func (s *RiskService) Check(ctx context.Context, input RiskInput) error {
	var rules []domain.RiskRule
	if err := s.store.WithContext(ctx).Where("enabled = ?", true).Find(&rules).Error; err != nil {
		return err
	}
	for _, rule := range rules {
		switch rule.Type {
		case domain.RiskRuleLimit:
			if rule.Currency == input.Currency && rule.LimitAmount > 0 && input.Amount > rule.LimitAmount {
				s.block(ctx, input, rule, "amount exceeds limit")
				return apperror.ErrRiskRejected
			}
		case domain.RiskRuleBlacklist:
			if rule.Subject == fmt.Sprint(input.AccountID) {
				s.block(ctx, input, rule, "account is blacklisted")
				return apperror.ErrRiskRejected
			}
		}
	}
	return nil
}

func (s *RiskService) block(ctx context.Context, input RiskInput, rule domain.RiskRule, reason string) {
	s.audit.Record(ctx, AuditEvent{
		ActorID:    input.ActorID,
		Action:     domain.AuditRiskBlocked,
		Resource:   "risk_rule",
		ResourceID: fmt.Sprint(rule.ID),
		Detail: map[string]any{
			"account_id": input.AccountID,
			"type":       input.Type,
			"amount":     input.Amount,
			"currency":   input.Currency,
			"reason":     reason,
		},
	})
}
