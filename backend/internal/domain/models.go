package domain

import (
	"time"

	"gorm.io/gorm"
)

const (
	RoleAdmin           = "admin"
	RoleFinanceOperator = "finance_operator"
	RoleAuditor         = "auditor"

	AccountStatusActive = "active"
	AccountStatusFrozen = "frozen"
	AccountStatusClosed = "closed"

	TransactionPending    = "pending"
	TransactionProcessing = "processing"
	TransactionSucceeded  = "succeeded"
	TransactionFailed     = "failed"
	TransactionReversed   = "reversed"

	EntryDebit  = "debit"
	EntryCredit = "credit"

	RiskRuleLimit     = "limit"
	RiskRuleBlacklist = "blacklist"
	RiskRuleFrequency = "frequency"

	AuditLogin          = "login"
	AuditFundsOperation = "funds_operation"
	AuditPermission     = "permission_change"
	AuditRiskBlocked    = "risk_blocked"
)

type BaseModel struct {
	ID        uint64         `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type User struct {
	BaseModel
	Name         string `gorm:"size:80;not null" json:"name"`
	Email        string `gorm:"size:160;uniqueIndex;not null" json:"email"`
	PasswordHash string `gorm:"size:255;not null" json:"-"`
	Status       string `gorm:"size:32;not null;default:active" json:"status"`
	Roles        []Role `gorm:"many2many:user_roles;" json:"roles,omitempty"`
}

type Role struct {
	BaseModel
	Code        string       `gorm:"size:80;uniqueIndex;not null" json:"code"`
	Name        string       `gorm:"size:80;not null" json:"name"`
	Permissions []Permission `gorm:"many2many:role_permissions;" json:"permissions,omitempty"`
}

type Permission struct {
	BaseModel
	Code string `gorm:"size:120;uniqueIndex;not null" json:"code"`
	Name string `gorm:"size:120;not null" json:"name"`
}

type Customer struct {
	BaseModel
	Name       string `gorm:"size:120;not null" json:"name"`
	Email      string `gorm:"size:160;index" json:"email"`
	Phone      string `gorm:"size:40;index" json:"phone"`
	KYCStatus  string `gorm:"size:32;not null;default:pending" json:"kyc_status"`
	RiskLevel  string `gorm:"size:32;not null;default:normal" json:"risk_level"`
	ExternalID string `gorm:"size:80;uniqueIndex" json:"external_id"`
}

type Account struct {
	BaseModel
	CustomerID uint64           `gorm:"index;not null" json:"customer_id"`
	AccountNo  string           `gorm:"size:64;uniqueIndex;not null" json:"account_no"`
	Name       string           `gorm:"size:120;not null" json:"name"`
	Type       string           `gorm:"size:40;not null;default:cash" json:"type"`
	Status     string           `gorm:"size:32;not null;default:active" json:"status"`
	Customer   Customer         `json:"customer,omitempty"`
	Balances   []AccountBalance `json:"balances,omitempty"`
}

type AccountBalance struct {
	BaseModel
	AccountID       uint64 `gorm:"uniqueIndex:idx_account_currency;not null" json:"account_id"`
	Currency        string `gorm:"size:3;uniqueIndex:idx_account_currency;not null" json:"currency"`
	AvailableAmount int64  `gorm:"not null;default:0" json:"available_amount"`
	FrozenAmount    int64  `gorm:"not null;default:0" json:"frozen_amount"`
	Version         uint64 `gorm:"not null;default:1" json:"version"`
}

type Transaction struct {
	BaseModel
	TransactionNo  string  `gorm:"size:64;uniqueIndex;not null" json:"transaction_no"`
	Type           string  `gorm:"size:40;index;not null" json:"type"`
	Status         string  `gorm:"size:32;index;not null" json:"status"`
	FromAccountID  *uint64 `gorm:"index" json:"from_account_id,omitempty"`
	ToAccountID    *uint64 `gorm:"index" json:"to_account_id,omitempty"`
	Amount         int64   `gorm:"not null" json:"amount"`
	Currency       string  `gorm:"size:3;index;not null" json:"currency"`
	IdempotencyKey string  `gorm:"size:160;index" json:"idempotency_key"`
	Reason         string  `gorm:"size:255" json:"reason"`
	FailureReason  string  `gorm:"size:255" json:"failure_reason"`
}

type LedgerJournal struct {
	BaseModel
	TransactionID uint64        `gorm:"uniqueIndex;not null" json:"transaction_id"`
	JournalNo     string        `gorm:"size:64;uniqueIndex;not null" json:"journal_no"`
	Description   string        `gorm:"size:255" json:"description"`
	Entries       []LedgerEntry `gorm:"foreignKey:JournalID;references:ID" json:"entries,omitempty"`
}

type LedgerEntry struct {
	BaseModel
	JournalID uint64 `gorm:"index;not null" json:"journal_id"`
	AccountID uint64 `gorm:"index;not null" json:"account_id"`
	Direction string `gorm:"size:10;not null" json:"direction"`
	Amount    int64  `gorm:"not null" json:"amount"`
	Currency  string `gorm:"size:3;index;not null" json:"currency"`
	Memo      string `gorm:"size:255" json:"memo"`
}

type RiskRule struct {
	BaseModel
	Name        string `gorm:"size:120;not null" json:"name"`
	Type        string `gorm:"size:40;index;not null" json:"type"`
	Enabled     bool   `gorm:"not null;default:true" json:"enabled"`
	Currency    string `gorm:"size:3" json:"currency"`
	LimitAmount int64  `gorm:"not null;default:0" json:"limit_amount"`
	Subject     string `gorm:"size:120;index" json:"subject"`
	Description string `gorm:"size:255" json:"description"`
}

type AuditLog struct {
	BaseModel
	ActorID    *uint64 `gorm:"index" json:"actor_id,omitempty"`
	Action     string  `gorm:"size:80;index;not null" json:"action"`
	Resource   string  `gorm:"size:120;index;not null" json:"resource"`
	ResourceID string  `gorm:"size:80;index" json:"resource_id"`
	IP         string  `gorm:"size:64" json:"ip"`
	UserAgent  string  `gorm:"size:255" json:"user_agent"`
	Detail     string  `gorm:"type:text" json:"detail"`
}

type ReconciliationTask struct {
	BaseModel
	TaskNo      string `gorm:"size:64;uniqueIndex;not null" json:"task_no"`
	BusinessDay string `gorm:"size:10;index;not null" json:"business_day"`
	Status      string `gorm:"size:32;index;not null;default:pending" json:"status"`
	Matched     int64  `gorm:"not null;default:0" json:"matched"`
	Mismatched  int64  `gorm:"not null;default:0" json:"mismatched"`
	Remark      string `gorm:"size:255" json:"remark"`
}
