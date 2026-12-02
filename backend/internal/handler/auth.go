package handler

import (
	"errors"
	"net/http"
	"net/mail"
	"strings"
	"time"

	backendauth "github.com/explorekh/backend/internal/auth"
	"github.com/explorekh/backend/internal/middleware"
	"github.com/explorekh/backend/internal/models"
	"github.com/explorekh/backend/internal/repository"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_request", "Invalid registration data.")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.FullName = strings.TrimSpace(req.FullName)
	if _, err := mail.ParseAddress(req.Email); err != nil || req.Email != strings.TrimSpace(req.Email) {
		respondError(c, http.StatusBadRequest, "invalid_email", "A valid email address is required.")
		return
	}
	if len(req.Password) < 8 {
		respondError(c, http.StatusBadRequest, "invalid_password", "Password must be at least 8 characters.")
		return
	}
	if req.FullName == "" {
		respondError(c, http.StatusBadRequest, "invalid_name", "Full name is required.")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Could not process password.")
		return
	}

	user, err := h.Auth.CreateUser(c.Request.Context(), req.Email, string(hash), req.FullName)
	if errors.Is(err, repository.ErrEmailExists) {
		respondError(c, http.StatusConflict, "email_exists", "An account with this email already exists.")
		return
	}
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Could not create account.")
		return
	}

	response, err := h.issueAuthTokens(c, user)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Could not create session.")
		return
	}
	respondData(c, http.StatusCreated, response)
}

func (h *Handler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_request", "Invalid login data.")
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	user, passwordHash, err := h.Auth.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil {
		respondError(c, http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect.")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		respondError(c, http.StatusUnauthorized, "invalid_credentials", "Email or password is incorrect.")
		return
	}

	response, err := h.issueAuthTokens(c, user)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Could not create session.")
		return
	}
	respondData(c, http.StatusOK, response)
}

func (h *Handler) Refresh(c *gin.Context) {
	var req models.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.RefreshToken) == "" {
		respondError(c, http.StatusBadRequest, "invalid_request", "Refresh token is required.")
		return
	}

	hash := backendauth.HashRefreshToken(req.RefreshToken)
	userID, err := h.Auth.GetRefreshTokenUser(c.Request.Context(), hash)
	if err != nil {
		respondError(c, http.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid or expired.")
		return
	}
	user, err := h.Auth.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		respondError(c, http.StatusUnauthorized, "invalid_refresh_token", "Refresh token is invalid.")
		return
	}
	if err := h.Auth.RevokeRefreshToken(c.Request.Context(), hash); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Could not rotate refresh token.")
		return
	}

	response, err := h.issueAuthTokens(c, user)
	if err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Could not create session.")
		return
	}
	respondData(c, http.StatusOK, response)
}

func (h *Handler) Logout(c *gin.Context) {
	var req models.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_request", "Invalid logout data.")
		return
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		respondError(c, http.StatusBadRequest, "invalid_request", "Refresh token is required.")
		return
	}

	hash := backendauth.HashRefreshToken(req.RefreshToken)
	if err := h.Auth.RevokeRefreshToken(c.Request.Context(), hash); err != nil {
		respondError(c, http.StatusInternalServerError, "internal_error", "Could not logout.")
		return
	}
	respondData(c, http.StatusOK, gin.H{"loggedOut": true})
}

func (h *Handler) Me(c *gin.Context) {
	claims, ok := middleware.AuthClaims(c)
	if !ok {
		respondError(c, http.StatusUnauthorized, "unauthorized", "Authentication is required.")
		return
	}
	user, err := h.Auth.GetUserByID(c.Request.Context(), claims.UserID)
	if err != nil {
		respondError(c, http.StatusUnauthorized, "unauthorized", "User no longer exists.")
		return
	}
	respondData(c, http.StatusOK, user)
}

func (h *Handler) issueAuthTokens(c *gin.Context, user models.AuthUser) (models.AuthResponse, error) {
	access, err := backendauth.GenerateAccessToken(
		h.Config.JWTSecret,
		h.Config.JWTIssuer,
		h.Config.AccessTTL,
		user.ID,
		user.Role,
	)
	if err != nil {
		return models.AuthResponse{}, err
	}
	refresh, err := backendauth.GenerateRefreshToken()
	if err != nil {
		return models.AuthResponse{}, err
	}

	expiresAt := time.Now().Add(h.Config.RefreshTTL)
	if err := h.Auth.SaveRefreshToken(c.Request.Context(), user.ID, backendauth.HashRefreshToken(refresh), expiresAt); err != nil {
		return models.AuthResponse{}, err
	}

	return models.AuthResponse{
		User:         user,
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int64(h.Config.AccessTTL.Seconds()),
	}, nil
}
