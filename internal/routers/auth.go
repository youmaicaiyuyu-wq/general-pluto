package routers

import (
	"github.com/gin-gonic/gin"

	"github.com/youmaicaiyuyu-wq/general-pluto/internal/handler"
)

func init() {
	apiV1RouterFns = append(apiV1RouterFns, func(group *gin.RouterGroup) {
		authRouter(group, handler.NewAuthHandler())
	})
}

func authRouter(group *gin.RouterGroup, h handler.AuthHandler) {
	g := group.Group("/auth")

	g.POST("/login", h.Login)     // [post] /api/auth/login
	g.POST("/refresh", h.Refresh) // [post] /api/auth/refresh
	g.POST("/logout", h.Logout)   // [post] /api/auth/logout
	g.GET("/codes", h.Codes)      // [get] /api/auth/codes
}
