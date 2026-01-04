package routers

import (
	"github.com/gin-gonic/gin"

	"github.com/youmaicaiyuyu-wq/general-pluto/internal/handler"
)

func init() {
	apiV1RouterFns = append(apiV1RouterFns, func(group *gin.RouterGroup) {
		menuAllRouter(group, handler.NewMenuAllHandler())
	})
}

func menuAllRouter(group *gin.RouterGroup, h handler.MenuAllHandler) {
	g := group.Group("/menu")

	g.GET("/all", h.GetAll) // [get] /api/menu/all
}
