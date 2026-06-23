package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/baguesputra/enterprise-auth-service-go/internal/helpers"
	"github.com/baguesputra/enterprise-auth-service-go/internal/services"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{
		authService: services.NewAuthService(),
	}
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(
	c *gin.Context,
) {

	var req RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {

		helpers.Error(
			c,
			http.StatusBadRequest,
			"invalid request",
		)

		return
	}

	err := h.authService.Register(
		req.Name,
		req.Email,
		req.Password,
	)

	if err != nil {

		helpers.Error(
			c,
			http.StatusBadRequest,
			err.Error(),
		)

		return
	}

	helpers.Success(
		c,
		http.StatusCreated,
		"user registered successfully",
		gin.H{
			"email": req.Email,
		},
	)
}