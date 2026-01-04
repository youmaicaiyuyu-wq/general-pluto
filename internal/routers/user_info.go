package routers

import (
	"github.com/gin-gonic/gin"

	"github.com/youmaicaiyuyu-wq/general-pluto/internal/handler"
)

func init() {
	apiV1RouterFns = append(apiV1RouterFns, func(group *gin.RouterGroup) {
		userInfoRouter(group, handler.NewUserInfoHandler())
	})
}

func userInfoRouter(group *gin.RouterGroup, h handler.UserInfoHandler) {
	g := group.Group("/user")

	g.GET("/info", h.GetInfo) // [get] /api/user/info
}
