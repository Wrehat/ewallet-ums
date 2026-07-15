package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/Wrehat/ewallet-ums/internal/domain"
	jwtutil "github.com/Wrehat/ewallet-ums/pkg/jwtUtil"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type userUsecase struct {
	repo      domain.UserRepository
	log       *zap.Logger
	jwtSecret []byte
}

func NewUserUsecase(rp domain.UserRepository, log *zap.Logger, secretKey string) domain.UserUseCase {
	return &userUsecase{
		repo:      rp,
		log:       log,
		jwtSecret: []byte(secretKey),
	}
}

func (u *userUsecase) Register(ctx context.Context, req domain.User) (domain.User, error) {

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}

	req.Password = string(passwordHash)

	if err := u.repo.CreateUser(ctx, &req); err != nil {
		return domain.User{}, err
	}

	req.Password = ""

	return req, nil
}

func (u *userUsecase) Login(ctx context.Context, username, password string) (domain.User, string, string, error) {

	user, err := u.repo.GetUser(ctx, username)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return domain.User{}, "", "", domain.ErrInvalidCredentials
		}
		return domain.User{}, "", "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return domain.User{}, "", "", domain.ErrInvalidCredentials
	}

	accessToken, accessTokenExpiry, err := jwtutil.GenerateAccessToken(ctx, user.ID, user.Username, user.FullName, user.Email, u.jwtSecret)
	if err != nil {
		return domain.User{}, "", "", err
	}

	refreshToken, refreshTokenExpiry, err := jwtutil.GenerateRefreshToken(ctx, user.ID, u.jwtSecret)
	if err != nil {
		return domain.User{}, "", "", err
	}

	session := domain.UserSession{
		UserID:              uint(user.ID),
		Token:               accessToken,
		RefreshToken:        refreshToken,
		TokenExpired:        accessTokenExpiry,
		RefreshTokenExpired: refreshTokenExpiry,
	}

	if err := u.repo.CreateSession(ctx, &session); err != nil {
		u.log.Error("failed to create session", zap.Error(err))
		return domain.User{}, "", "", err
	}

	user.Password = ""

	return *user, accessToken, refreshToken, nil
}

func (u *userUsecase) Logout(ctx context.Context, token string) error {
	if err := u.repo.DeleteUserSession(ctx, token); err != nil {
		return err
	}

	return nil
}

func (u *userUsecase) Refresh(ctx context.Context, refreshToken string) (string, error) {
	_, err := jwtutil.ValidateRefreshToken(refreshToken, u.jwtSecret)
	if err != nil {
		return "", err
	}

	session, err := u.repo.GetUserSessionByRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", err
	}

	if time.Now().After(session.RefreshTokenExpired) {
		return "", domain.ErrTokenExpired
	}

	user, err := u.repo.GetUserByID(ctx, int(session.UserID))
	if err != nil {
		return "", err
	}

	newAccessToken, expire, err := jwtutil.GenerateAccessToken(ctx, user.ID, user.Username, user.FullName, user.Email, u.jwtSecret)
	if err != nil {
		return "", err
	}

	if err := u.repo.UpdateTokenByRefreshToken(ctx, newAccessToken, refreshToken, expire); err != nil {
		return "", err
	}

	return newAccessToken, nil
}

func (u *userUsecase) ValidateToken(ctx context.Context, token string) (*jwtutil.ClaimToken, error) {
	claim, err := jwtutil.ValidateAccessToken(token, u.jwtSecret)
	if err != nil {
		return nil, err
	}

	_, err = u.repo.GetUserSessionByToken(ctx, token)
	if err != nil {
		return nil, err
	}

	return claim, nil
}
