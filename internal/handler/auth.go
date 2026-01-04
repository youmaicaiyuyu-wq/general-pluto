package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/go-dev-frame/sponge/pkg/gin/middleware"
	"github.com/go-dev-frame/sponge/pkg/gin/response"
	"github.com/go-dev-frame/sponge/pkg/logger"

	"github.com/youmaicaiyuyu-wq/general-pluto/internal/database"
	"github.com/youmaicaiyuyu-wq/general-pluto/internal/types"
)

var _ AuthHandler = (*authHandler)(nil)

// AuthHandler defining the handler interface
type AuthHandler interface {
	Login(c *gin.Context)
	Refresh(c *gin.Context)
	Logout(c *gin.Context)
	Codes(c *gin.Context)
}

type authHandler struct{}

// NewAuthHandler creating the handler interface
func NewAuthHandler() AuthHandler {
	return &authHandler{}
}

// Login handle login
// @Summary Login
// @Description Login with username and password
// @Tags auth
// @Accept json
// @Produce json
// @Param data body types.LoginRequest true "login params"
// @Success 200 {object} types.LoginReply{}
// @Router /api/auth/login [post]
func (h *authHandler) Login(c *gin.Context) {
	form := &types.LoginRequest{}
	if err := c.ShouldBindJSON(form); err != nil {
		logger.Warn("ShouldBindJSON error: ", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Output(c, http.StatusBadRequest)
		return
	}

	form.Username = strings.TrimSpace(form.Username)
	if form.Username == "" || form.Password == "" {
		response.Output(c, http.StatusBadRequest)
		return
	}

	ctx := middleware.WrapCtx(c)
	user, err := getUserByUsername(ctx, form.Username)
	if err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			response.Output(c, http.StatusUnauthorized)
			return
		}
		logger.Error("getUserByUsername error", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Output(c, http.StatusInternalServerError)
		return
	}

	if user.Password != form.Password {
		response.Output(c, http.StatusUnauthorized)
		return
	}

	token, err := newAccessToken()
	if err != nil {
		logger.Error("newAccessToken error", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Output(c, http.StatusInternalServerError)
		return
	}

	payload := tokenPayload{
		UserID:   user.ID,
		Username: user.Username,
		Roles:    parseRoles(user.Roles),
	}
	if err := storeToken(ctx, token, payload); err != nil {
		logger.Error("storeToken error", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Output(c, http.StatusInternalServerError)
		return
	}

	response.Success(c, types.LoginReply{AccessToken: token})
}

// Refresh refresh token
// @Summary Refresh access token
// @Description Refresh access token
// @Tags auth
// @Produce json
// @Success 200 {object} types.RefreshReply{}
// @Router /api/auth/refresh [post]
func (h *authHandler) Refresh(c *gin.Context) {
	ctx := middleware.WrapCtx(c)
	token := extractBearerToken(c.GetHeader("Authorization"))
	if token == "" {
		response.Output(c, http.StatusUnauthorized)
		return
	}

	payload, err := loadToken(ctx, token)
	if err != nil {
		logger.Error("loadToken error", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Output(c, http.StatusInternalServerError)
		return
	}
	if payload == nil {
		response.Output(c, http.StatusUnauthorized)
		return
	}

	newToken, err := newAccessToken()
	if err != nil {
		logger.Error("newAccessToken error", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Output(c, http.StatusInternalServerError)
		return
	}

	if err := storeToken(ctx, newToken, *payload); err != nil {
		logger.Error("storeToken error", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Output(c, http.StatusInternalServerError)
		return
	}

	_ = deleteToken(ctx, token)

	response.Success(c, types.RefreshReply{
		Data:   newToken,
		Status: 0,
	})
}

// Logout handle logout
// @Summary Logout
// @Description Logout current user
// @Tags auth
// @Produce json
// @Success 200 {object} response.Result{}
// @Router /api/auth/logout [post]
func (h *authHandler) Logout(c *gin.Context) {
	ctx := middleware.WrapCtx(c)
	token := extractBearerToken(c.GetHeader("Authorization"))
	if token != "" {
		_ = deleteToken(ctx, token)
	}
	response.Success(c)
}

// Codes return access codes
// @Summary Access codes
// @Description Get access codes for current user
// @Tags auth
// @Produce json
// @Success 200 {object} response.Result{}
// @Router /api/auth/codes [get]
func (h *authHandler) Codes(c *gin.Context) {
	ctx := middleware.WrapCtx(c)
	token := extractBearerToken(c.GetHeader("Authorization"))
	if token == "" {
		response.Output(c, http.StatusUnauthorized)
		return
	}

	payload, err := loadToken(ctx, token)
	if err != nil {
		logger.Error("loadToken error", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Output(c, http.StatusInternalServerError)
		return
	}
	if payload == nil {
		response.Output(c, http.StatusUnauthorized)
		return
	}

	response.Success(c, payload.Roles)
}
