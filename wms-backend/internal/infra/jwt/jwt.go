package jwt

import (
	"errors"
	"fmt"
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
)

type Kind string

const (
	KindAccess  Kind = "access"
	KindRefresh Kind = "refresh"
)

type Claims struct {
	UserID string `json:"uid"`
	Email  string `json:"em"`
	Role   string `json:"role"`
	Kind   Kind   `json:"kind"`
	jwtv5.RegisteredClaims
}

type Manager struct {
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
	issuer        string
}

func New(accessSecret, refreshSecret string, accessTTL, refreshTTL time.Duration, issuer string) *Manager {
	return &Manager{
		accessSecret:  []byte(accessSecret),
		refreshSecret: []byte(refreshSecret),
		accessTTL:     accessTTL,
		refreshTTL:    refreshTTL,
		issuer:        issuer,
	}
}

func (m *Manager) Sign(userID, email, role string, kind Kind) (string, time.Time, error) {
	now := time.Now()
	var (
		secret []byte
		ttl    time.Duration
	)
	switch kind {
	case KindAccess:
		secret, ttl = m.accessSecret, m.accessTTL
	case KindRefresh:
		secret, ttl = m.refreshSecret, m.refreshTTL
	default:
		return "", time.Time{}, fmt.Errorf("unknown kind: %s", kind)
	}
	exp := now.Add(ttl)
	claims := Claims{
		UserID: userID,
		Email:  email,
		Role:   role,
		Kind:   kind,
		RegisteredClaims: jwtv5.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   userID,
			IssuedAt:  jwtv5.NewNumericDate(now),
			ExpiresAt: jwtv5.NewNumericDate(exp),
		},
	}
	tok := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)
	signed, err := tok.SignedString(secret)
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, exp, nil
}

func (m *Manager) Parse(tokenStr string, kind Kind) (*Claims, error) {
	var secret []byte
	switch kind {
	case KindAccess:
		secret = m.accessSecret
	case KindRefresh:
		secret = m.refreshSecret
	default:
		return nil, errors.New("invalid kind")
	}

	parsed, err := jwtv5.ParseWithClaims(tokenStr, &Claims{}, func(t *jwtv5.Token) (any, error) {
		if _, ok := t.Method.(*jwtv5.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid {
		return nil, errors.New("invalid claims")
	}
	if claims.Kind != kind {
		return nil, errors.New("token kind mismatch")
	}
	return claims, nil
}
