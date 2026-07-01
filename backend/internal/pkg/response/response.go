package response

import (
	"errors"
	"net/http"

	"financial-system/backend/internal/pkg/apperror"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Body struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

type Page struct {
	Items any   `json:"items"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Size  int   `json:"size"`
}

func OK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, Body{Code: "OK", Message: "success", Data: data})
}

func Created(c *gin.Context, data any) {
	c.JSON(http.StatusCreated, Body{Code: "OK", Message: "created", Data: data})
}

func Error(c *gin.Context, err error) {
	var appErr apperror.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.HTTPStatus, Body{Code: appErr.Code, Message: appErr.Message})
		return
	}
	var validationErr validator.ValidationErrors
	if errors.As(err, &validationErr) {
		c.JSON(http.StatusBadRequest, Body{Code: apperror.ErrInvalidInput.Code, Message: apperror.ErrInvalidInput.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, Body{Code: apperror.ErrInternal.Code, Message: apperror.ErrInternal.Message})
}
