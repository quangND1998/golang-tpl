package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/metadata"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/infrastructure/config"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
)

// AuthService handles JWT and API-Key authentication
type AuthService struct {
	config *config.Config
	logger *logger.Logger
}

// JWTClaims represents JWT token claims
type JWTClaims struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
	Source      string   `json:"source"`
	jwt.RegisteredClaims
}

// APIKeyInfo represents API key information
type APIKeyInfo struct {
	Key         string    `json:"key"`
	APIKey      string    `json:"api_key"`
	KeyID       string    `json:"key_id"`
	PartnerID   string    `json:"partner_id"`
	IsActive    bool      `json:"is_active"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
	Permissions []string  `json:"permissions"`
}

// NewAuthApplicationService creates a new authentication application service
func NewAuthApplicationService(cfg *config.Config, logger *logger.Logger) *AuthService {
	return &AuthService{
		config: cfg,
		logger: logger,
	}
}

// ValidateJWT validates JWT token and returns claims
func (a *AuthService) ValidateJWT(token string) (*JWTClaims, error) {
	if token == "" {
		return nil, errors.New("JWT token is empty")
	}

	// Parse JWT token
	claims := &JWTClaims{}
	parsedToken, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		// Validate signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(a.config.Auth.JWT.SecretKey), nil
	})

	if err != nil {
		a.logger.Error("JWT parsing failed", "error", err)
		return nil, fmt.Errorf("invalid JWT token: %w", err)
	}

	if !parsedToken.Valid {
		return nil, errors.New("JWT token is invalid")
	}

	// Validate claims
	if claims.UserID == "" {
		return nil, errors.New("JWT token missing user_id")
	}

	// Check expiration
	if claims.ExpiresAt != nil && claims.ExpiresAt.Before(time.Now()) {
		return nil, errors.New("JWT token has expired")
	}

	a.logger.Debug("JWT validation successful",
		"user_id", claims.UserID,
		"username", claims.Username,
		"source", claims.Source)

	return claims, nil
}

// ValidateAPIKey validates API key and returns key information
func (a *AuthService) ValidateAPIKey(apiKey string) (*APIKeyInfo, error) {
	if apiKey == "" {
		return nil, errors.New("API key is empty")
	}

	// Check against configured API keys
	for _, configuredKey := range a.config.Auth.APIKey.Keys {
		if apiKey == configuredKey {
			// For now, return basic info. In production, this should query database
			return &APIKeyInfo{
				Key:         apiKey,
				PartnerID:   "default-partner",
				IsActive:    true,
				ExpiresAt:   time.Now().Add(24 * time.Hour), // 24 hours from now
				Permissions: []string{"read", "write"},
			}, nil
		}
	}

	// Safe logging - handle short API keys
	if len(apiKey) >= 8 {
		a.logger.Error("API key validation failed", "api_key", apiKey[:8]+"...")
	} else {
		a.logger.Error("API key validation failed", "api_key", "***")
	}
	return nil, errors.New("invalid API key")
}

// ExtractJWTFromContext extracts JWT token from gRPC context
func (a *AuthService) ExtractJWTFromContext(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", errors.New("no metadata found in context")
	}

	jwtTokens := md.Get("x-jwt")
	if len(jwtTokens) == 0 {
		return "", errors.New("no JWT token found in metadata")
	}

	return jwtTokens[0], nil
}

// ExtractAPIKeyFromContext extracts API key from gRPC context
func (a *AuthService) ExtractAPIKeyFromContext(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", errors.New("no metadata found in context")
	}

	apiKeys := md.Get("x-apikey")
	if len(apiKeys) == 0 {
		return "", errors.New("no API key found in metadata")
	}

	return apiKeys[0], nil
}

// ExtractSourceFromContext extracts source from gRPC context
func (a *AuthService) ExtractSourceFromContext(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", errors.New("no metadata found in context")
	}

	sources := md.Get("x-source")
	if len(sources) == 0 {
		return "", errors.New("no source found in metadata")
	}

	return sources[0], nil
}

// GenerateJWT generates a new JWT token for testing purposes
func (a *AuthService) GenerateJWT(userID, username, email string, roles []string) (string, error) {
	claims := &JWTClaims{
		UserID:   userID,
		Username: username,
		Email:    email,
		Roles:    roles,
		Source:   "public-http",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    a.config.Auth.JWT.Issuer,
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(a.config.Auth.JWT.ExpirationTime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(a.config.Auth.JWT.SecretKey))
}

// ValidateUserPermissions validates if user has required permissions
func (a *AuthService) ValidateUserPermissions(claims *JWTClaims, requiredRoles []string) bool {
	if len(requiredRoles) == 0 {
		return true // No specific roles required
	}

	for _, requiredRole := range requiredRoles {
		for _, userRole := range claims.Roles {
			if userRole == requiredRole {
				return true
			}
		}
	}

	return false
}

// ValidateAPIKeyPermissions validates if API key has required permissions
func (a *AuthService) ValidateAPIKeyPermissions(keyInfo *APIKeyInfo, requiredPermissions []string) bool {
	if len(requiredPermissions) == 0 {
		return true // No specific permissions required
	}

	for _, requiredPerm := range requiredPermissions {
		for _, keyPerm := range keyInfo.Permissions {
			if keyPerm == requiredPerm {
				return true
			}
		}
	}

	return false
}

// GetUserFromContext extracts user information from JWT claims in context
func (a *AuthService) GetUserFromContext(ctx context.Context) (*JWTClaims, error) {
	user, ok := ctx.Value("user").(*JWTClaims)
	if !ok {
		return nil, errors.New("no user information found in context")
	}
	return user, nil
}

// GetAPIKeyFromContext extracts API key information from context
func (a *AuthService) GetAPIKeyFromContext(ctx context.Context) (*APIKeyInfo, error) {
	apiKey, ok := ctx.Value("api_key").(*APIKeyInfo)
	if !ok {
		return nil, errors.New("no API key information found in context")
	}
	return apiKey, nil
}

// TokenResponse represents authentication token response
type TokenResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int64     `json:"expires_in"`
	IssuedAt     time.Time `json:"issued_at"`
	UserInfo     *UserInfo `json:"user_info"`
}

// UserInfo represents user information in token response
type UserInfo struct {
	UserID      string   `json:"user_id"`
	Username    string   `json:"username"`
	Email       string   `json:"email"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// Login authenticates user and returns tokens
func (a *AuthService) Login(ctx context.Context, username, password string) (*TokenResponse, error) {
	// Simple demo authentication - in production, this should query database
	if username == "user1" && password == "password1" {
		accessToken, err := a.GenerateJWT("user1", "user1", "user1@example.com", []string{"user"})
		if err != nil {
			return nil, fmt.Errorf("failed to generate access token: %w", err)
		}

		refreshToken, err := a.GenerateJWT("user1", "user1", "user1@example.com", []string{"refresh"})
		if err != nil {
			return nil, fmt.Errorf("failed to generate refresh token: %w", err)
		}

		return &TokenResponse{
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			TokenType:    "Bearer",
			ExpiresIn:    int64(a.config.Auth.JWT.ExpirationTime.Seconds()),
			IssuedAt:     time.Now(),
			UserInfo: &UserInfo{
				UserID:      "user1",
				Username:    "user1",
				Email:       "user1@example.com",
				Roles:       []string{"user"},
				Permissions: []string{"read", "write"},
			},
		}, nil
	}

	return nil, errors.New("invalid credentials")
}

// RefreshToken generates new access token from refresh token
func (a *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	claims, err := a.ValidateJWT(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	// Check if token has refresh role
	hasRefreshRole := false
	for _, role := range claims.Roles {
		if role == "refresh" {
			hasRefreshRole = true
			break
		}
	}

	if !hasRefreshRole {
		return nil, errors.New("invalid refresh token role")
	}

	// Generate new access token
	accessToken, err := a.GenerateJWT(claims.UserID, claims.Username, claims.Email, []string{"user"})
	if err != nil {
		return nil, fmt.Errorf("failed to generate new access token: %w", err)
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken, // Keep same refresh token
		TokenType:    "Bearer",
		ExpiresIn:    int64(a.config.Auth.JWT.ExpirationTime.Seconds()),
		IssuedAt:     time.Now(),
		UserInfo: &UserInfo{
			UserID:      claims.UserID,
			Username:    claims.Username,
			Email:       claims.Email,
			Roles:       []string{"user"},
			Permissions: claims.Permissions,
		},
	}, nil
}

// RevokeToken revokes a token (in production, this should blacklist the token)
func (a *AuthService) RevokeToken(ctx context.Context, token string) error {
	// In production, this should add token to blacklist
	a.logger.Info("Token revoked", "token", token[:8]+"...")
	return nil
}

// ValidateToken validates a token and returns claims
func (a *AuthService) ValidateToken(ctx context.Context, token string) (*JWTClaims, error) {
	return a.ValidateJWT(token)
}

// GenerateAPIKey generates a new API key for testing purposes
func (a *AuthService) GenerateAPIKey(ctx context.Context, name, description string, permissions []string, expiresAt time.Time) (*APIKeyInfo, error) {
	// In production, this should generate a secure API key and store in database
	apiKey := fmt.Sprintf("ak_%s_%d", name, time.Now().Unix())

	return &APIKeyInfo{
		Key:         apiKey,
		APIKey:      apiKey,
		KeyID:       fmt.Sprintf("key_%d", time.Now().Unix()),
		PartnerID:   name,
		IsActive:    true,
		ExpiresAt:   expiresAt,
		CreatedAt:   time.Now(),
		Permissions: permissions,
	}, nil
}
