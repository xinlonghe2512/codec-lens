package token

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrExpiredToken = errors.New("token has expired")
)

type Claims struct {
	UserID      string   `json:"user_id"`
	UserRole    string   `json:"user_role"`
	Permissions []string `json:"permissions,omitempty"`
	jwt.RegisteredClaims
}

type Manager struct {
	secret    []byte
	issuer    string
	audience  string
	accessTTL time.Duration
}

func NewManager(secret string, issuer string, audience string, accessTTL time.Duration) (*Manager, error) {
	if secret == "" {
		return nil, errors.New("JWT secret cannot be empty")
	}

	if issuer == "" {
		return nil, errors.New("JWT issuer cannot be empty")
	}

	if audience == "" {
		return nil, errors.New("JWT audience cannot be empty")
	}

	if accessTTL <= 0 {
		return nil, errors.New("JWT access token TTL must be positive")
	}

	return &Manager{
		secret: []byte(secret),
		issuer: issuer,
	}, nil
}

func (m *Manager) Generate(
	userID string,
	userRole string,
	permissions []string,
	duration time.Duration,
) (string, error) {
	now := time.Now()

	claims := Claims{
		UserID:      userID,
		UserRole:    userRole,
		Permissions: permissions,
		Subject:     userID,
		IssuedAt:    jwt.NewNumericDate(now),
		ExpiresAt:   jwt.NewNumericDate(now.Add(m.accessTTL)),
		Issuer:      m.issuer,
		Audience:    jwt.ClaimStrings{m.audience},
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := jwtToken.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}

	return signedToken, nil
}

func (m *Manager) Validate(tokenString string) (*Claims, error) {
	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (interface{}, error) {
			return m.secret, nil
		},
		jwt.WithIssuer(m.issuer),
		jwt.WithAudience(m.audience),
		jwt.WithExpirationRequired(),
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}

		return nil, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}

	claims, ok := parsedToken.Claims.(*Claims)
	if !ok || !parsedToken.Valid || claims.UserID == "" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
