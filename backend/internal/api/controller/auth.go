package controller

import (
	"financial-system/backend/internal/api/middleware"
	"financial-system/backend/internal/pkg/apperror"
	"financial-system/backend/internal/pkg/response"
	"financial-system/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthController struct {
	services *service.Container
}

func NewAuthController(services *service.Container) *AuthController {
	return &AuthController{services: services}
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (ctl *AuthController) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, err)
		return
	}
	result, err := ctl.services.Auth.Login(c.Request.Context(), req.Email, req.Password, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, result)
}

func (ctl *AuthController) Me(c *gin.Context) {
	userID := middleware.UserID(c)
	if userID == nil {
		response.Error(c, apperror.ErrUnauthorized)
		return
	}
	user, err := ctl.services.Auth.Me(c.Request.Context(), *userID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, user)
}
