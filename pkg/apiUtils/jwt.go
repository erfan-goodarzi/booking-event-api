package apiUtils

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var ErrInvalidToken = errors.New("invalid access token")

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

func GenerateToken(secret, email, userId string) (*TokenPair, error) {
	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"email":  email,
		"userId": userId,
		"exp":    time.Now().Add(time.Minute * 15).Unix(),
	})

	accessTokenStr, err := accessToken.SignedString([]byte(secret))
	if err != nil {
		return nil, err
	}

	refreshTokenStr := uuid.New().String()

	return &TokenPair{
		AccessToken:  accessTokenStr,
		RefreshToken: refreshTokenStr,
	}, nil
}

func VerifyToken(secret, token string) (string, error) {
	parsedToken, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, fmt.Errorf("unexpected signing method %q, want HMAC", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	if !parsedToken.Valid {
		return "", ErrInvalidToken
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)

	if !ok {
		return "", fmt.Errorf("%w: claims have an unexpected type", ErrInvalidToken)
	}

	userId, ok := claims["userId"].(string)

	if !ok {
		return "", fmt.Errorf("%w: userId claim is missing or is not a string", ErrInvalidToken)
	}

	return userId, nil
}
