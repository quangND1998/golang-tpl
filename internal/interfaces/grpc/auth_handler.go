package grpc

import (
	"context"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/internal/application/service"
	"gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/logger"
	authv1 "gitlab.saobang.vn/nextpay1/nextlend/go/go125-tpl/pkg/pb/auth/v1"
)

// AuthHandler implements AuthServiceServer
type AuthHandler struct {
	authv1.UnimplementedAuthServiceServer
	authService *service.AuthService
	logger      *logger.Logger
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService, logger *logger.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Login authenticates user and returns tokens
func (h *AuthHandler) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.LoginResponse, error) {
	h.logger.InfoContext(ctx, "Login request received", "username", req.Username)

	if req.Username == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "username and password are required")
	}

	// Authenticate user
	tokens, err := h.authService.Login(ctx, req.Username, req.Password)
	if err != nil {
		h.logger.WarnContext(ctx, "Login failed", "username", req.Username, "error", err)
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}

	return &authv1.LoginResponse{
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    tokens.TokenType,
		ExpiresIn:    tokens.ExpiresIn,
		IssuedAt:     timestamppb.New(tokens.IssuedAt),
		UserInfo: &authv1.UserInfo{
			UserId:      tokens.UserInfo.UserID,
			Username:    tokens.UserInfo.Username,
			Email:       tokens.UserInfo.Email,
			Roles:       tokens.UserInfo.Roles,
			Permissions: tokens.UserInfo.Permissions,
		},
	}, nil
}

// RefreshToken refreshes an access token using refresh token
func (h *AuthHandler) RefreshToken(ctx context.Context, req *authv1.RefreshTokenRequest) (*authv1.RefreshTokenResponse, error) {
	h.logger.InfoContext(ctx, "Refresh token request received")

	if req.RefreshToken == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh token is required")
	}

	// Refresh token
	tokens, err := h.authService.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		h.logger.WarnContext(ctx, "Token refresh failed", "error", err)
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}

	return &authv1.RefreshTokenResponse{
		AccessToken: tokens.AccessToken,
		TokenType:   tokens.TokenType,
		ExpiresIn:   tokens.ExpiresIn,
		IssuedAt:    timestamppb.New(tokens.IssuedAt),
	}, nil
}

// Logout invalidates current token
func (h *AuthHandler) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	h.logger.InfoContext(ctx, "Logout request received")

	// Extract token from request or metadata
	token := req.Token
	if token == "" {
		token = extractTokenFromMetadata(ctx)
	}

	if token == "" {
		return nil, status.Error(codes.InvalidArgument, "token is required")
	}

	// Revoke token
	if err := h.authService.RevokeToken(ctx, token); err != nil {
		h.logger.ErrorContext(ctx, "Logout failed", "error", err)
		return nil, status.Error(codes.Internal, "failed to logout")
	}

	return &authv1.LogoutResponse{
		Success: true,
		Message: "Successfully logged out",
	}, nil
}

// ValidateToken validates current token and returns claims
func (h *AuthHandler) ValidateToken(ctx context.Context, req *authv1.ValidateTokenRequest) (*authv1.ValidateTokenResponse, error) {
	h.logger.InfoContext(ctx, "Validate token request received")

	// Extract token from metadata
	token := extractTokenFromMetadata(ctx)
	if token == "" {
		return nil, status.Error(codes.Unauthenticated, "token not found in metadata")
	}

	// Validate token
	claims, err := h.authService.ValidateToken(ctx, token)
	if err != nil {
		h.logger.WarnContext(ctx, "Token validation failed", "error", err)
		return &authv1.ValidateTokenResponse{
			Valid: false,
		}, nil
	}

	return &authv1.ValidateTokenResponse{
		Valid: true,
		UserInfo: &authv1.UserInfo{
			UserId:      claims.UserID,
			Username:    claims.Username,
			Roles:       claims.Roles,
			Permissions: claims.Permissions,
		},
		ExpiresAt: timestamppb.New(claims.ExpiresAt.Time),
	}, nil
}

// GenerateAPIKey generates a new API key (admin only)
func (h *AuthHandler) GenerateAPIKey(ctx context.Context, req *authv1.GenerateAPIKeyRequest) (*authv1.GenerateAPIKeyResponse, error) {
	h.logger.InfoContext(ctx, "Generate API key request received", "name", req.Name)

	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	// TODO: Check if user has admin permissions

	// Generate API key
	expiresAt := req.ExpiresAt.AsTime()
	apiKeyInfo, err := h.authService.GenerateAPIKey(ctx, req.Name, req.Description, req.Permissions, expiresAt)
	if err != nil {
		h.logger.ErrorContext(ctx, "Failed to generate API key", "error", err)
		return nil, status.Error(codes.Internal, "failed to generate API key")
	}

	return &authv1.GenerateAPIKeyResponse{
		ApiKey:    apiKeyInfo.APIKey,
		KeyId:     apiKeyInfo.KeyID,
		CreatedAt: timestamppb.New(apiKeyInfo.CreatedAt),
		ExpiresAt: timestamppb.New(apiKeyInfo.ExpiresAt),
	}, nil
}

// extractTokenFromMetadata extracts JWT token from gRPC metadata
func extractTokenFromMetadata(ctx context.Context) string {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ""
	}

	// Try to get from Authorization header
	authHeaders := md.Get("authorization")
	if len(authHeaders) > 0 {
		authHeader := authHeaders[0]
		// Extract token from "Bearer <token>" format
		parts := strings.Split(authHeader, " ")
		if len(parts) == 2 && parts[0] == "Bearer" {
			return parts[1]
		}
	}

	return ""
}
