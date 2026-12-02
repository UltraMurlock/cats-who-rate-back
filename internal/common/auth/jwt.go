package auth

import (
	"cats-who-rate-back/internal/common/config"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("expired token")
)

type Claims struct {
	Login string `json:"login,omitempty"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret []byte
	ttl    time.Duration
}

func NewJWTManager(cfg config.AuthConfig) (*JWTManager, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}

	return &JWTManager{secret: []byte(cfg.Secret), ttl: cfg.TTL}, nil
}

func (m *JWTManager) Generate(userID int, login string) (string, time.Time, error) {
	now := time.Now()
	expiresAt := now.Add(m.ttl)

	claims := Claims{
		Login: login,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(userID),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("auth: sign token: %w", err)
	}

	return signed, expiresAt, nil
}

func (m *JWTManager) Parse(tokenString string) (*Claims, error) {
	claims := &Claims{}

	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("auth: unexpected signing method: %v", t.Header["alg"])
		}

		return m.secret, nil
	})

	if errors.Is(err, jwt.ErrTokenExpired) {
		return nil, fmt.Errorf("auth: parse token: %w", ErrExpiredToken)
	}

	if err != nil {
		return nil, fmt.Errorf("auth: parse token: %w", ErrInvalidToken)
	}

	return claims, nil
}

func (c *Claims) UserID() (int, error) {
	id, err := strconv.Atoi(c.Subject)
	if err != nil {
		return 0, fmt.Errorf("auth: parse subject: %w", ErrInvalidToken)
	}

	return id, nil
}

func validateConfig(c config.AuthConfig) error {
	if len(c.Secret) < 32 {
		return fmt.Errorf("config: secret must be at least 32 bytes")
	}

	if c.TTL <= 0 {
		return fmt.Errorf("config: ttl must be > 0")
	}

	return nil
}
