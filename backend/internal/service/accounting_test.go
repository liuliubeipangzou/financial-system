package service

import (
	"errors"
	"testing"

	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/pkg/apperror"
)

func TestValidateBalancedLinesRejectsUnbalancedEntries(t *testing.T) {
	err := validateBalancedLines(100, []ledgerLine{
		{AccountID: 1, Direction: domain.EntryDebit},
		{AccountID: 2, Direction: domain.EntryDebit},
	})
	if !errors.Is(err, apperror.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestValidateBalancedLinesAcceptsBalancedEntries(t *testing.T) {
	err := validateBalancedLines(100, []ledgerLine{
		{AccountID: 1, Direction: domain.EntryDebit},
		{AccountID: 2, Direction: domain.EntryCredit},
	})
	if err != nil {
		t.Fatalf("expected balanced entries, got %v", err)
	}
}

func TestNextNoIncludesPrefix(t *testing.T) {
	no := nextNo("TRX")
	if len(no) < 12 || no[:3] != "TRX" {
		t.Fatalf("unexpected generated number: %s", no)
	}
}
