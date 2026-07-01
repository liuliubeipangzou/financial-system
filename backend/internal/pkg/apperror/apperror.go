package apperror

import "net/http"

type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
}

func (e AppError) Error() string {
	return e.Message
}

func New(code string, message string, status int) AppError {
	return AppError{Code: code, Message: message, HTTPStatus: status}
}

var (
	ErrInvalidInput     = New("INVALID_INPUT", "请求参数不合法", http.StatusBadRequest)
	ErrUnauthorized     = New("UNAUTHORIZED", "请先登录", http.StatusUnauthorized)
	ErrForbidden        = New("FORBIDDEN", "权限不足", http.StatusForbidden)
	ErrNotFound         = New("NOT_FOUND", "资源不存在", http.StatusNotFound)
	ErrConflict         = New("CONFLICT", "资源状态冲突", http.StatusConflict)
	ErrRiskRejected     = New("RISK_REJECTED", "交易被风控规则拦截", http.StatusUnprocessableEntity)
	ErrInsufficientFund = New("INSUFFICIENT_FUND", "账户可用余额不足", http.StatusUnprocessableEntity)
	ErrInternal         = New("INTERNAL_ERROR", "系统内部错误", http.StatusInternalServerError)
)
