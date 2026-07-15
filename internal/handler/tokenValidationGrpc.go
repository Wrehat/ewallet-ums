package handler

import (
	"context"
	"errors"

	"github.com/Wrehat/ewallet-ums/internal/domain"
	"github.com/Wrehat/ewallet-ums/pkg/proto/tokenValidation"
	"go.uber.org/zap"
)

type TokenValidationGrpcHandler struct {
	usecase domain.UserUseCase
	log     *zap.Logger
	tokenValidation.UnimplementedTokenValidationServer
}

func NewTokenValidationGrpcHandler(uc domain.UserUseCase, log *zap.Logger) *TokenValidationGrpcHandler {
	return &TokenValidationGrpcHandler{
		usecase: uc,
		log:     log,
	}
}

func (h *TokenValidationGrpcHandler) ValidateToken(ctx context.Context, req *tokenValidation.TokenRequest) (*tokenValidation.TokenResponse, error) {
	if req.Token == "" {
		h.log.Warn("token is required", zap.Error(errors.New("token is empty")))
		return &tokenValidation.TokenResponse{
			Message: "token is empty",
		}, nil
	}

	claims, err := h.usecase.ValidateToken(ctx, req.Token)
	if err != nil {
		h.log.Warn("token invalid", zap.Error(err))
		return &tokenValidation.TokenResponse{
			Message: "invalid or expired token",
		}, nil
	}

	h.log.Info("gRPC validation success", zap.Int("user_id", claims.UserID))
	return &tokenValidation.TokenResponse{
		Message: "success",
		Data: &tokenValidation.UserData{
			UserId:   int64(claims.UserID),
			Username: claims.Username,
			FullName: claims.Fullname,
			Email:    claims.Email,
		},
	}, nil
}
