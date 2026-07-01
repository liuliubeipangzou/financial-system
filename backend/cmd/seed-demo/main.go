package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"financial-system/backend/internal/config"
	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/repository"
)

type demoCustomer struct {
	Name       string
	Email      string
	Phone      string
	RiskLevel  string
	ExternalID string
	Accounts   []demoAccount
}

type demoAccount struct {
	AccountNo string
	Name      string
	Type      string
	Balances  map[string]int64
	Frozen    map[string]int64
}

type demoTransaction struct {
	No             string
	Type           string
	FromAccountNo  string
	ToAccountNo    string
	Amount         int64
	Currency       string
	Reason         string
	IdempotencyKey string
}

func main() {
	ctx := context.Background()
	cfg := config.Load()

	db, err := repository.OpenMySQL(cfg.DatabaseDSN(), cfg.DBLogLevel)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}
	store := repository.NewStore(db)

	if err := seedDemo(ctx, store); err != nil {
		log.Fatalf("seed demo data: %v", err)
	}
	log.Print("demo data is ready")
}

func seedDemo(ctx context.Context, store *repository.Store) error {
	customers := []demoCustomer{
		{
			Name: "星河科技有限公司", Email: "finance@galaxy-tech.example", Phone: "13800010001", RiskLevel: "normal", ExternalID: "DEMO-CUST-001",
			Accounts: []demoAccount{
				{AccountNo: "DEMO-CNY-001", Name: "星河科技 CNY 运营户", Type: "operating", Balances: map[string]int64{"CNY": 25876000}, Frozen: map[string]int64{"CNY": 320000}},
				{AccountNo: "DEMO-USD-001", Name: "星河科技 USD 结算户", Type: "settlement", Balances: map[string]int64{"USD": 1254300}},
			},
		},
		{
			Name: "海棠贸易有限公司", Email: "ops@haitang-trade.example", Phone: "13800010002", RiskLevel: "normal", ExternalID: "DEMO-CUST-002",
			Accounts: []demoAccount{
				{AccountNo: "DEMO-CNY-002", Name: "海棠贸易 CNY 基本户", Type: "cash", Balances: map[string]int64{"CNY": 18439000}, Frozen: map[string]int64{"CNY": 780000}},
			},
		},
		{
			Name: "北辰供应链", Email: "cashier@beichen-supply.example", Phone: "13800010003", RiskLevel: "watch", ExternalID: "DEMO-CUST-003",
			Accounts: []demoAccount{
				{AccountNo: "DEMO-CNY-003", Name: "北辰供应链 CNY 资金户", Type: "cash", Balances: map[string]int64{"CNY": 7365000}},
			},
		},
		{
			Name: "澜舟资本", Email: "settlement@lanzhou-capital.example", Phone: "13800010004", RiskLevel: "vip", ExternalID: "DEMO-CUST-004",
			Accounts: []demoAccount{
				{AccountNo: "DEMO-CNY-004", Name: "澜舟资本 CNY 托管户", Type: "custody", Balances: map[string]int64{"CNY": 90455000}, Frozen: map[string]int64{"CNY": 1200000}},
				{AccountNo: "DEMO-USD-004", Name: "澜舟资本 USD 托管户", Type: "custody", Balances: map[string]int64{"USD": 4428000}},
			},
		},
		{
			Name: "测试黑名单客户", Email: "risk@example.invalid", Phone: "13800019999", RiskLevel: "blocked", ExternalID: "DEMO-CUST-005",
			Accounts: []demoAccount{
				{AccountNo: "DEMO-CNY-005", Name: "黑名单演示账户", Type: "cash", Balances: map[string]int64{"CNY": 50000}},
			},
		},
	}

	accountIDs := map[string]uint64{}
	for _, item := range customers {
		customer, err := upsertCustomer(ctx, store, item)
		if err != nil {
			return err
		}
		for _, account := range item.Accounts {
			created, err := upsertAccount(ctx, store, customer.ID, account)
			if err != nil {
				return err
			}
			accountIDs[account.AccountNo] = created.ID
			for currency, amount := range account.Balances {
				frozen := account.Frozen[currency]
				if err := upsertBalance(ctx, store, created.ID, currency, amount, frozen); err != nil {
					return err
				}
			}
		}
	}

	if err := seedRiskRules(ctx, store, accountIDs["DEMO-CNY-005"]); err != nil {
		return err
	}
	if err := seedTransactions(ctx, store, accountIDs); err != nil {
		return err
	}
	if err := seedReconciliation(ctx, store); err != nil {
		return err
	}
	return seedAuditLogs(ctx, store)
}

func upsertCustomer(ctx context.Context, store *repository.Store, input demoCustomer) (*domain.Customer, error) {
	customer := domain.Customer{
		Name: input.Name, Email: input.Email, Phone: input.Phone, KYCStatus: "verified", RiskLevel: input.RiskLevel, ExternalID: input.ExternalID,
	}
	err := store.WithContext(ctx).Where("external_id = ?", input.ExternalID).Assign(customer).FirstOrCreate(&customer).Error
	return &customer, err
}

func upsertAccount(ctx context.Context, store *repository.Store, customerID uint64, input demoAccount) (*domain.Account, error) {
	account := domain.Account{
		CustomerID: customerID, AccountNo: input.AccountNo, Name: input.Name, Type: input.Type, Status: domain.AccountStatusActive,
	}
	err := store.WithContext(ctx).Where("account_no = ?", input.AccountNo).Assign(account).FirstOrCreate(&account).Error
	return &account, err
}

func upsertBalance(ctx context.Context, store *repository.Store, accountID uint64, currency string, available int64, frozen int64) error {
	balance := domain.AccountBalance{
		AccountID: accountID, Currency: currency, AvailableAmount: available, FrozenAmount: frozen, Version: 1,
	}
	return store.WithContext(ctx).Where("account_id = ? AND currency = ?", accountID, currency).Assign(balance).FirstOrCreate(&balance).Error
}

func seedRiskRules(ctx context.Context, store *repository.Store, blockedAccountID uint64) error {
	rules := []domain.RiskRule{
		{Name: "CNY 单笔转账限额 50 万", Type: domain.RiskRuleLimit, Enabled: true, Currency: "CNY", LimitAmount: 50000000, Description: "超过 50 万元的单笔 CNY 交易需要人工复核"},
		{Name: "USD 单笔转账限额 10 万", Type: domain.RiskRuleLimit, Enabled: true, Currency: "USD", LimitAmount: 10000000, Description: "超过 10 万美元的单笔交易需要人工复核"},
		{Name: "黑名单账户拦截", Type: domain.RiskRuleBlacklist, Enabled: true, Subject: fmt.Sprint(blockedAccountID), Description: "演示黑名单账户，资金类操作会被风控拦截"},
	}
	for _, rule := range rules {
		if err := store.WithContext(ctx).Where("name = ?", rule.Name).Assign(rule).FirstOrCreate(&rule).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedTransactions(ctx context.Context, store *repository.Store, accounts map[string]uint64) error {
	var existing int64
	if err := store.WithContext(ctx).Model(&domain.Transaction{}).Where("idempotency_key LIKE ?", "demo:%").Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		log.Printf("demo transactions already exist: %d", existing)
		return nil
	}

	transactions := []demoTransaction{
		{No: "DEMO-TRX-0001", Type: "deposit", ToAccountNo: "DEMO-CNY-001", Amount: 8800000, Currency: "CNY", Reason: "客户充值入金", IdempotencyKey: "demo:deposit:0001"},
		{No: "DEMO-TRX-0002", Type: "transfer", FromAccountNo: "DEMO-CNY-001", ToAccountNo: "DEMO-CNY-002", Amount: 1260000, Currency: "CNY", Reason: "供应链货款结算", IdempotencyKey: "demo:transfer:0002"},
		{No: "DEMO-TRX-0003", Type: "withdraw", FromAccountNo: "DEMO-CNY-002", Amount: 530000, Currency: "CNY", Reason: "客户提现出金", IdempotencyKey: "demo:withdraw:0003"},
		{No: "DEMO-TRX-0004", Type: "transfer", FromAccountNo: "DEMO-CNY-004", ToAccountNo: "DEMO-CNY-003", Amount: 2180000, Currency: "CNY", Reason: "托管资金划转", IdempotencyKey: "demo:transfer:0004"},
		{No: "DEMO-TRX-0005", Type: "deposit", ToAccountNo: "DEMO-USD-004", Amount: 750000, Currency: "USD", Reason: "美元账户入金", IdempotencyKey: "demo:deposit:0005"},
		{No: "DEMO-TRX-0006", Type: "transfer", FromAccountNo: "DEMO-USD-004", ToAccountNo: "DEMO-USD-001", Amount: 185000, Currency: "USD", Reason: "跨境结算付款", IdempotencyKey: "demo:transfer:0006"},
	}

	return store.Transaction(ctx, func(tx *repository.Store) error {
		for _, item := range transactions {
			trx, err := createDemoTransaction(ctx, tx, item, accounts)
			if err != nil {
				return err
			}
			if err := createDemoJournal(ctx, tx, trx); err != nil {
				return err
			}
		}
		return nil
	})
}

func createDemoTransaction(ctx context.Context, store *repository.Store, input demoTransaction, accounts map[string]uint64) (*domain.Transaction, error) {
	var fromID *uint64
	var toID *uint64
	if input.FromAccountNo != "" {
		id := accounts[input.FromAccountNo]
		fromID = &id
	}
	if input.ToAccountNo != "" {
		id := accounts[input.ToAccountNo]
		toID = &id
	}
	trx := domain.Transaction{
		TransactionNo:  input.No,
		Type:           input.Type,
		Status:         domain.TransactionSucceeded,
		FromAccountID:  fromID,
		ToAccountID:    toID,
		Amount:         input.Amount,
		Currency:       input.Currency,
		IdempotencyKey: input.IdempotencyKey,
		Reason:         input.Reason,
	}
	return &trx, store.WithContext(ctx).Create(&trx).Error
}

func createDemoJournal(ctx context.Context, store *repository.Store, trx *domain.Transaction) error {
	journal := domain.LedgerJournal{
		TransactionID: trx.ID,
		JournalNo:     "DEMO-JRN-" + trx.TransactionNo[len(trx.TransactionNo)-4:],
		Description:   trx.Reason,
	}
	if err := store.WithContext(ctx).Create(&journal).Error; err != nil {
		return err
	}

	entries := make([]domain.LedgerEntry, 0, 2)
	switch trx.Type {
	case "deposit":
		entries = append(entries,
			demoEntry(journal.ID, *trx.ToAccountID, domain.EntryDebit, trx),
			demoEntry(journal.ID, *trx.ToAccountID, domain.EntryCredit, trx),
		)
	case "withdraw":
		entries = append(entries,
			demoEntry(journal.ID, *trx.FromAccountID, domain.EntryDebit, trx),
			demoEntry(journal.ID, *trx.FromAccountID, domain.EntryCredit, trx),
		)
	default:
		entries = append(entries,
			demoEntry(journal.ID, *trx.FromAccountID, domain.EntryDebit, trx),
			demoEntry(journal.ID, *trx.ToAccountID, domain.EntryCredit, trx),
		)
	}
	return store.WithContext(ctx).Create(&entries).Error
}

func demoEntry(journalID uint64, accountID uint64, direction string, trx *domain.Transaction) domain.LedgerEntry {
	return domain.LedgerEntry{
		JournalID: journalID,
		AccountID: accountID,
		Direction: direction,
		Amount:    trx.Amount,
		Currency:  trx.Currency,
		Memo:      trx.Type,
	}
}

func seedReconciliation(ctx context.Context, store *repository.Store) error {
	tasks := []domain.ReconciliationTask{
		{TaskNo: "DEMO-RECON-20260701-CNY", BusinessDay: "2026-07-01", Status: "matched", Matched: 128, Mismatched: 0, Remark: "CNY 日终对账平衡"},
		{TaskNo: "DEMO-RECON-20260701-USD", BusinessDay: "2026-07-01", Status: "mismatched", Matched: 42, Mismatched: 1, Remark: "USD 渠道手续费尾差待复核"},
		{TaskNo: "DEMO-RECON-20260702-CNY", BusinessDay: "2026-07-02", Status: "pending", Matched: 0, Mismatched: 0, Remark: "待执行"},
	}
	for _, task := range tasks {
		if err := store.WithContext(ctx).Where("task_no = ?", task.TaskNo).Assign(task).FirstOrCreate(&task).Error; err != nil {
			return err
		}
	}
	return nil
}

func seedAuditLogs(ctx context.Context, store *repository.Store) error {
	var existing int64
	if err := store.WithContext(ctx).Model(&domain.AuditLog{}).Where("resource_id LIKE ?", "demo:%").Count(&existing).Error; err != nil {
		return err
	}
	if existing > 0 {
		return nil
	}
	now := time.Now()
	logs := []domain.AuditLog{
		{Action: domain.AuditLogin, Resource: "auth", ResourceID: "demo:login", IP: "127.0.0.1", UserAgent: "Demo Seeder", Detail: `{"email":"admin@example.com","result":"success"}`},
		{Action: domain.AuditFundsOperation, Resource: "transfer", ResourceID: "demo:transfer:0002", Detail: `{"amount":1260000,"currency":"CNY","status":"succeeded"}`},
		{Action: domain.AuditRiskBlocked, Resource: "risk_rule", ResourceID: "demo:risk:blocklist", Detail: `{"reason":"account is blacklisted","status":"blocked"}`},
	}
	for i := range logs {
		logs[i].CreatedAt = now.Add(time.Duration(i) * time.Minute)
		logs[i].UpdatedAt = logs[i].CreatedAt
	}
	return store.WithContext(ctx).Create(&logs).Error
}
