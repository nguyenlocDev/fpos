package handler

import (
	"net/http"

	"pos/internal/transport/http/apierror"
	"pos/internal/transport/http/jwtutil"
	"pos/internal/usecase"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	usecase    *usecase.AuthUsecase
	jwtSecret  string
}

func NewAuthHandler(uc *usecase.AuthUsecase, jwtSecret string) *AuthHandler {
	return &AuthHandler{usecase: uc, jwtSecret: jwtSecret}
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", apierror.ValidationMessage(err)))
		return
	}

	user, err := h.usecase.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusUnauthorized, "unauthorized", err.Error()))
		return
	}

	token, err := jwtutil.Generate(user.ID, user.Role, h.jwtSecret)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusInternalServerError, "internal_error", "could not generate token"))
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": user.ID, "email": user.Email, "role": user.Role, "token": token})
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierror.Respond(c, apierror.New(http.StatusBadRequest, "bad_request", err.Error()))
		return
	}

	id, err := h.usecase.Register(c.Request.Context(), req.Email, req.Password, req.Role)
	if err != nil {
		apierror.Respond(c, apierror.New(http.StatusInternalServerError, "internal_error", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}
