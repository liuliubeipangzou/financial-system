package controller

import (
	"financial-system/backend/internal/api/middleware"
	"financial-system/backend/internal/pkg/apperror"
	"financial-system/backend/internal/pkg/response"
	"financial-system/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AccountingController struct {
	services *service.Container
}

func NewAccountingController(services *service.Container) *AccountingController {
	return &AccountingController{services: services}
}

func (ctl *AccountingController) Deposit(c *gin.Context) {
	var req service.MoneyRequest
	if !bindFunds(c, &req) {
		return
	}
	req.ActorID = middleware.UserID(c)
	trx, err := ctl.services.Accounting.Deposit(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, trx)
}

func (ctl *AccountingController) Withdraw(c *gin.Context) {
	var req service.MoneyRequest
	if !bindFunds(c, &req) {
		return
	}
	req.ActorID = middleware.UserID(c)
	trx, err := ctl.services.Accounting.Withdraw(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, trx)
}

func (ctl *AccountingController) Transfer(c *gin.Context) {
	var req service.TransferRequest
	if !bindFunds(c, &req) {
		return
	}
	req.ActorID = middleware.UserID(c)
	trx, err := ctl.services.Accounting.Transfer(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, trx)
}

func (ctl *AccountingController) Freeze(c *gin.Context) {
	var req service.FreezeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.ActorID = middleware.UserID(c)
	balance, err := ctl.services.Accounting.Freeze(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, balance)
}

func (ctl *AccountingController) Unfreeze(c *gin.Context) {
	var req service.FreezeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	req.ActorID = middleware.UserID(c)
	balance, err := ctl.services.Accounting.Unfreeze(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, balance)
}

func bindFunds(c *gin.Context, req any) bool {
	if c.GetHeader("Idempotency-Key") == "" {
		response.Error(c, apperror.ErrInvalidInput)
		return false
	}
	if err := c.ShouldBindJSON(req); err != nil {
		response.Error(c, err)
		return false
	}
	switch r := req.(type) {
	case *service.MoneyRequest:
		r.IdempotencyKey = c.GetHeader("Idempotency-Key")
	case *service.TransferRequest:
		r.IdempotencyKey = c.GetHeader("Idempotency-Key")
	}
	return true
}
