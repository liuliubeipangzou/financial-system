package controller

import (
	"strconv"

	"financial-system/backend/internal/domain"
	"financial-system/backend/internal/pkg/response"
	"financial-system/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AdminController struct {
	services *service.Container
}

func NewAdminController(services *service.Container) *AdminController {
	return &AdminController{services: services}
}

func (ctl *AdminController) Dashboard(c *gin.Context) {
	data, err := ctl.services.Admin.Dashboard(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, data)
}

func (ctl *AdminController) CreateCustomer(c *gin.Context) {
	var customer domain.Customer
	if err := c.ShouldBindJSON(&customer); err != nil {
		response.Error(c, err)
		return
	}
	if err := ctl.services.Admin.CreateCustomer(c.Request.Context(), &customer); err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, customer)
}

func (ctl *AdminController) ListCustomers(c *gin.Context) {
	items, total, err := ctl.services.Admin.ListCustomers(c.Request.Context(), page(c), size(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, response.Page{Items: items, Total: total, Page: page(c), Size: size(c)})
}

type createAccountRequest struct {
	CustomerID uint64 `json:"customer_id" binding:"required"`
	Name       string `json:"name" binding:"required"`
	Type       string `json:"type"`
	Currency   string `json:"currency" binding:"required,len=3"`
}

func (ctl *AdminController) CreateAccount(c *gin.Context) {
	var req createAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	account := domain.Account{CustomerID: req.CustomerID, Name: req.Name, Type: req.Type}
	if account.Type == "" {
		account.Type = "cash"
	}
	if err := ctl.services.Admin.CreateAccount(c.Request.Context(), &account, req.Currency); err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, account)
}

func (ctl *AdminController) ListAccounts(c *gin.Context) {
	items, total, err := ctl.services.Admin.ListAccounts(c.Request.Context(), page(c), size(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, response.Page{Items: items, Total: total, Page: page(c), Size: size(c)})
}

func (ctl *AdminController) ListTransactions(c *gin.Context) {
	items, total, err := ctl.services.Admin.ListTransactions(c.Request.Context(), page(c), size(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, response.Page{Items: items, Total: total, Page: page(c), Size: size(c)})
}

func (ctl *AdminController) ListLedgerEntries(c *gin.Context) {
	items, total, err := ctl.services.Admin.ListLedgerEntries(c.Request.Context(), page(c), size(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, response.Page{Items: items, Total: total, Page: page(c), Size: size(c)})
}

func (ctl *AdminController) ListAuditLogs(c *gin.Context) {
	items, total, err := ctl.services.Admin.ListAuditLogs(c.Request.Context(), page(c), size(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, response.Page{Items: items, Total: total, Page: page(c), Size: size(c)})
}

func (ctl *AdminController) ListRiskRules(c *gin.Context) {
	items, err := ctl.services.Admin.ListRiskRules(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, items)
}

func (ctl *AdminController) CreateRiskRule(c *gin.Context) {
	var rule domain.RiskRule
	if err := c.ShouldBindJSON(&rule); err != nil {
		response.Error(c, err)
		return
	}
	if err := ctl.services.Admin.SaveRiskRule(c.Request.Context(), &rule); err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, rule)
}

func (ctl *AdminController) ListReconciliationTasks(c *gin.Context) {
	items, total, err := ctl.services.Admin.ListReconciliationTasks(c.Request.Context(), page(c), size(c))
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, response.Page{Items: items, Total: total, Page: page(c), Size: size(c)})
}

func page(c *gin.Context) int {
	v, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	return v
}

func size(c *gin.Context) int {
	v, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	return v
}
