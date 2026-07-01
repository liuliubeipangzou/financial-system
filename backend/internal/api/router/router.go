package router

import (
	"net/http"

	"financial-system/backend/internal/api/controller"
	"financial-system/backend/internal/api/middleware"
	"financial-system/backend/internal/config"
	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/service"

	"github.com/gin-gonic/gin"
)

func New(cfg config.Config, services *service.Container) *gin.Engine {
	r := gin.New()
	_ = r.SetTrustedProxies([]string{"127.0.0.1", "::1"})
	r.Use(middleware.Recovery(), middleware.CORS(), middleware.RequestLogger())

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "app": cfg.AppName})
	})
	r.GET("/swagger", func(c *gin.Context) {
		c.JSON(http.StatusOK, docs())
	})

	authCtl := controller.NewAuthController(services)
	adminCtl := controller.NewAdminController(services)
	accountingCtl := controller.NewAccountingController(services)

	api := r.Group("/api/v1")
	api.POST("/auth/login", authCtl.Login)

	protected := api.Group("")
	protected.Use(middleware.Auth(cfg))
	protected.GET("/auth/me", authCtl.Me)
	protected.GET("/dashboard", adminCtl.Dashboard)

	protected.GET("/customers", adminCtl.ListCustomers)
	protected.POST("/customers", middleware.RequireRoles(domain.RoleAdmin, domain.RoleFinanceOperator), adminCtl.CreateCustomer)
	protected.GET("/accounts", adminCtl.ListAccounts)
	protected.POST("/accounts", middleware.RequireRoles(domain.RoleAdmin, domain.RoleFinanceOperator), adminCtl.CreateAccount)

	protected.POST("/funds/deposit", middleware.RequireRoles(domain.RoleAdmin, domain.RoleFinanceOperator), accountingCtl.Deposit)
	protected.POST("/funds/withdraw", middleware.RequireRoles(domain.RoleAdmin, domain.RoleFinanceOperator), accountingCtl.Withdraw)
	protected.POST("/funds/transfer", middleware.RequireRoles(domain.RoleAdmin, domain.RoleFinanceOperator), accountingCtl.Transfer)
	protected.POST("/funds/freeze", middleware.RequireRoles(domain.RoleAdmin, domain.RoleFinanceOperator), accountingCtl.Freeze)
	protected.POST("/funds/unfreeze", middleware.RequireRoles(domain.RoleAdmin, domain.RoleFinanceOperator), accountingCtl.Unfreeze)

	protected.GET("/transactions", adminCtl.ListTransactions)
	protected.GET("/ledger-entries", adminCtl.ListLedgerEntries)
	protected.GET("/risk-rules", adminCtl.ListRiskRules)
	protected.POST("/risk-rules", middleware.RequireRoles(domain.RoleAdmin), adminCtl.CreateRiskRule)
	protected.GET("/audit-logs", middleware.RequireRoles(domain.RoleAdmin, domain.RoleAuditor), adminCtl.ListAuditLogs)
	protected.GET("/reconciliation-tasks", adminCtl.ListReconciliationTasks)

	return r
}

func docs() gin.H {
	return gin.H{
		"title":   "Financial Account System API",
		"version": "v1",
		"auth":    "Bearer JWT",
		"funds":   "资金类接口必须携带 Idempotency-Key 请求头",
		"routes": []string{
			"POST /api/v1/auth/login",
			"GET /api/v1/auth/me",
			"GET|POST /api/v1/customers",
			"GET|POST /api/v1/accounts",
			"POST /api/v1/funds/deposit",
			"POST /api/v1/funds/withdraw",
			"POST /api/v1/funds/transfer",
			"POST /api/v1/funds/freeze",
			"POST /api/v1/funds/unfreeze",
			"GET /api/v1/transactions",
			"GET /api/v1/ledger-entries",
			"GET|POST /api/v1/risk-rules",
			"GET /api/v1/audit-logs",
			"GET /api/v1/reconciliation-tasks",
		},
	}
}
