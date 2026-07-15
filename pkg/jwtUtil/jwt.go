package jwtutil

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type ClaimToken struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	Fullname string `json:"full_name"`
	Email    string `json:"email"`
	jwt.RegisteredClaims
}

const (
	AccessTokenDuration  = 15 * time.Minute
	RefreshTokenDuration = 72 * time.Hour
)

func GenerateAccessToken(ctx context.Context, userID int, username, fullname, email string, jwtSecret []byte) (string, time.Time, error) {
	now := time.Now()
	expiry := now.Add(AccessTokenDuration)

	claims := ClaimToken{
		UserID:   userID,
		Username: username,
		Fullname: fullname,
		Email:    email,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiry),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	strToken, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", time.Time{}, err
	}

	return strToken, expiry, nil
}

func GenerateRefreshToken(ctx context.Context, userID int, jwtSecret []byte) (string, time.Time, error) {
	now := time.Now()
	expiry := now.Add(RefreshTokenDuration)

	claims := jwt.RegisteredClaims{
		Subject:   fmt.Sprintf("%d", userID),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(expiry),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	strToken, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", time.Time{}, err
	}

	return strToken, expiry, nil
}

func ValidateAccessToken(token string, jwtSecret []byte) (*ClaimToken, error) {
	jwtToken, err := jwt.ParseWithClaims(token, &ClaimToken{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("failed to validate method jwt: %v", t.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := jwtToken.Claims.(*ClaimToken)
	if !ok || !jwtToken.Valid {
		return nil, fmt.Errorf("token invalid")
	}

	return claims, nil
}

func ValidateRefreshToken(token string, jwtSecret []byte) (*jwt.RegisteredClaims, error) {
	jwtToken, err := jwt.ParseWithClaims(token, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
		if _,ok := t.Method.(*jwt.SigningMethodHMAC); !ok{
			return nil, fmt.Errorf("failed to validate method jwt: %v", t.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		return  nil, err
	}

	claims, ok := jwtToken.Claims.(*jwt.RegisteredClaims)
	if !ok || !jwtToken.Valid {
		return nil, fmt.Errorf("token invalid")
	}

	return claims, nil

}