package handler

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/go-dev-frame/sponge/pkg/gin/middleware"
	"github.com/go-dev-frame/sponge/pkg/gin/response"
	"github.com/go-dev-frame/sponge/pkg/logger"

	"github.com/youmaicaiyuyu-wq/general-pluto/internal/database"
	"github.com/youmaicaiyuyu-wq/general-pluto/internal/ecode"
	"github.com/youmaicaiyuyu-wq/general-pluto/internal/types"
)

var _ UserInfoHandler = (*userInfoHandler)(nil)

// UserInfoHandler defining the handler interface
type UserInfoHandler interface {
	GetInfo(c *gin.Context)
}

type userInfoHandler struct{}

// NewUserInfoHandler creating the handler interface
func NewUserInfoHandler() UserInfoHandler {
	return &userInfoHandler{}
}

// GetInfo return user info
// @Summary User info
// @Description Get current user info
// @Tags user
// @Produce json
// @Success 200 {object} types.UserInfoReply{}
// @Router /api/user/info [get]
func (h *userInfoHandler) GetInfo(c *gin.Context) {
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

	user, err := getUserByUsername(ctx, payload.Username)
	if err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			response.Error(c, ecode.NotFound)
			return
		}
		logger.Error("getUserByUsername error", logger.Err(err), middleware.GCtxRequestIDField(c))
		response.Error(c, ecode.InternalServerError)
		return
	}

	info := types.UserInfoReply{
		UserID:   fmt.Sprintf("%d", user.ID),
		Username: user.Username,
		RealName: user.RealName,
		Avatar:   user.Avatar,
		Roles:    parseRoles(user.Roles),
		Desc:     user.DescText,
		HomePath: user.HomePath,
		Token:    token,
	}

	response.Success(c, info)
}
