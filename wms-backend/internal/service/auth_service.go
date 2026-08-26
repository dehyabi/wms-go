package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"golang.org/x/crypto/bcrypt"

	"github.com/wms/wms-backend/internal/apperr"
	"github.com/wms/wms-backend/internal/config"
	"github.com/wms/wms-backend/internal/domain/repository"
	"github.com/wms/wms-backend/internal/infra/jwt"
)

type AuthService struct {
	users  repository.UserRepository
	jwt    *jwt.Manager
	cfg    *config.Config
	log    zerolog.Logger
}

func NewAuthService(u repository.UserRepository, cfg *config.Config, log zerolog.Logger) *AuthService {
	return &AuthService{
		users: u,
		jwt:   jwt.New(cfg.JWTAccessSecret, cfg.JWTRefreshSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL, "wms-api"),
		cfg:   cfg,
		log:   log,
	}
}

type LoginResult struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	AccessExpiresAt  time.Time `json:"access_expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
	User             UserView  `json:"user"`
}

type UserView struct {
	ID       uuid.UUID `json:"id"`
	Email    string    `json:"email"`
	FullName string    `json:"full_name"`
	Role     string    `json:"role"`
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return nil, apperr.New(apperr.ErrValidation.Status, "VALIDATION", "Email and password are required")
	}
	user, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if e, ok := apperr.As(err); ok && e.Code == "USER_NOT_FOUND" {
			return nil, apperr.New(401, "INVALID_CREDENTIALS", "Invalid email or password")
		}
		return nil, err
	}
	if !user.IsActive {
		return nil, apperr.New(401, "ACCOUNT_DISABLED", "Account is disabled")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, apperr.New(401, "INVALID_CREDENTIALS", "Invalid email or password")
	}

	access, accessExp, err := s.jwt.Sign(user.ID.String(), user.Email, user.Role, jwt.KindAccess)
	if err != nil {
		return nil, fmt.Errorf("sign access: %w", err)
	}
	refresh, refreshExp, err := s.jwt.Sign(user.ID.String(), user.Email, user.Role, jwt.KindRefresh)
	if err != nil {
		return nil, fmt.Errorf("sign refresh: %w", err)
	}
	if err := s.users.UpdateLastLogin(ctx, user.ID); err != nil {
		s.log.Warn().Err(err).Msg("update last login failed")
	}

	return &LoginResult{
		AccessToken:      access,
		RefreshToken:     refresh,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		User: UserView{
			ID:       user.ID,
			Email:    user.Email,
			FullName: user.FullName,
			Role:     user.Role,
		},
	}, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*LoginResult, error) {
	if refreshToken == "" {
		return nil, apperr.New(401, "INVALID_REFRESH", "Refresh token required")
	}
	claims, err := s.jwt.Parse(refreshToken, jwt.KindRefresh)
	if err != nil {
		if errors.Is(err, jwtv5.ErrTokenExpired) || strings.Contains(strings.ToLower(err.Error()), "expired") {
			return nil, apperr.New(401, "REFRESH_EXPIRED", "Refresh token expired")
		}
		return nil, apperr.New(401, "INVALID_REFRESH", "Invalid refresh token")
	}
	uid, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, apperr.New(401, "INVALID_REFRESH", "Invalid refresh token")
	}
	user, err := s.users.FindByID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, apperr.New(401, "ACCOUNT_DISABLED", "Account is disabled")
	}
	access, accessExp, err := s.jwt.Sign(user.ID.String(), user.Email, user.Role, jwt.KindAccess)
	if err != nil {
		return nil, err
	}
	newRefresh, refreshExp, err := s.jwt.Sign(user.ID.String(), user.Email, user.Role, jwt.KindRefresh)
	if err != nil {
		return nil, err
	}
	return &LoginResult{
		AccessToken:      access,
		RefreshToken:     newRefresh,
		AccessExpiresAt:  accessExp,
		RefreshExpiresAt: refreshExp,
		User: UserView{
			ID:       user.ID,
			Email:    user.Email,
			FullName: user.FullName,
			Role:     user.Role,
		},
	}, nil
}

func (s *AuthService) Me(ctx context.Context, userID uuid.UUID) (*UserView, error) {
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &UserView{
		ID:       u.ID,
		Email:    u.Email,
		FullName: u.FullName,
		Role:     u.Role,
	}, nil
}

// JWT exposes the JWT manager so middleware can verify tokens.
func (s *AuthService) JWT() *jwt.Manager { return s.jwt }

// HashPassword is exported so the seed/admin-create script can hash passwords.
func HashPassword(plain string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(h), nil
}
