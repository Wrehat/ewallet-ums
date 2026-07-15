package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/Wrehat/ewallet-ums/internal/domain"
	"github.com/Wrehat/ewallet-ums/pkg/response"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type RegisterReq struct {
	Username    string `json:"username" binding:"required,min=3"`
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=6"`
	FullName    string `json:"full_name" binding:"required"`
	PhoneNumber string `json:"phone_number" binding:"required"`
	Address     string `json:"address"`
	Dob         string `json:"dob"`
}

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginRes struct {
	UserID       int    `json:"user_id"`
	Username     string `json:"username"`
	FullName     string `json:"full_name"`
	Email        string `json:"email"`
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

type userHandler struct {
	usecase domain.UserUseCase
	log     *zap.Logger
}

func NewUserHandler(uh domain.UserUseCase, log *zap.Logger) *userHandler {
	return &userHandler{
		usecase: uh,
		log:     log,
	}
}

func (h *userHandler) Register(c *gin.Context) {
	var req RegisterReq

	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("failed to parse request", zap.Error(err))
		response.JSON(c, http.StatusBadRequest, "format request tidak valid", nil)
		return
	}

	user := domain.User{
		Username:    req.Username,
		Email:       req.Email,
		Password:    req.Password,
		FullName:    req.FullName,
		PhoneNumber: req.PhoneNumber,
		Address:     req.Address,
		Dob:         req.Dob,
	}
	if user.Dob != "" {
		if _, err := time.Parse("2006-01-02", user.Dob); err != nil {
			h.log.Warn("invalid dob format", zap.Error(err))
			response.JSON(c, http.StatusBadRequest, "format dob harus YYYY-MM-DD", nil)
			return
		}
	}

	res, err := h.usecase.Register(c.Request.Context(), user)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	response.JSON(c, http.StatusOK, "success create user", res)
}

func (h *userHandler) Login(c *gin.Context) {
	var req LoginReq

	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Warn("faild to bind or validate request", zap.Error(err))
		response.JSON(c, http.StatusBadRequest, "failed to bind or validate login request", nil)
		return
	}

	userRes, token, refToken, err := h.usecase.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, domain.ErrInvalidCredentials) {
			h.log.Error("wrong username or password", zap.Error(err))
			response.JSON(c, http.StatusUnauthorized, domain.ErrInvalidCredentials.Error(), nil)
			return
		}
		h.log.Error("internal server error", zap.Error(err))
		response.JSON(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	res := LoginRes{
		UserID:       userRes.ID,
		Username:     userRes.Username,
		FullName:     userRes.FullName,
		Email:        userRes.Email,
		Token:        token,
		RefreshToken: refToken,
	}

	response.JSON(c, http.StatusOK, "login success", res)
}

func (h *userHandler) Logout(c *gin.Context) {
	token, exists := c.Get("token")
	if !exists {
		response.JSON(c, http.StatusUnauthorized, "unauthorized", nil)
		return
	}

	if err := h.usecase.Logout(c.Request.Context(), token.(string)); err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			h.log.Warn("logout attempted with non-existent session", zap.Error(err))
			response.JSON(c, http.StatusUnauthorized, "session not found", nil)
			return
		}
		h.log.Error("failed to logout", zap.Error(err))
		response.JSON(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	response.JSON(c, http.StatusOK, "logout success", nil)
}

func (h *userHandler) RefreshToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		response.JSON(c, http.StatusUnauthorized, "refresh token is required", nil)
		return
	}

	refreshToken := authHeader
	if strings.HasPrefix(authHeader, "Bearer ") {
		refreshToken = strings.TrimPrefix(authHeader, "Bearer ")
	}

	newAccessToken, err := h.usecase.Refresh(c.Request.Context(), refreshToken)
	if err != nil {
		if errors.Is(err, domain.ErrRecordNotFound) {
			h.log.Warn("failed to refresh access token", zap.Error(err))
			response.JSON(c, http.StatusUnauthorized, "invalid or expired refresh token", nil)
			return
		}
		if errors.Is(err, domain.ErrTokenExpired) {
			h.log.Warn("token is expired", zap.Error(err))
			response.JSON(c, http.StatusUnauthorized, err.Error(), nil)
			return
		}
		h.log.Error("internal server error", zap.Error(err))
		response.JSON(c, http.StatusInternalServerError, "internal server error", nil)
		return
	}

	response.JSON(c, http.StatusOK, "refresh token success", newAccessToken)
}
