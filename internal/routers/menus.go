package routers

import (
	"github.com/gin-gonic/gin"

	"github.com/youmaicaiyuyu-wq/general-pluto/internal/handler"
)

func init() {
	apiV1RouterFns = append(apiV1RouterFns, func(group *gin.RouterGroup) {
		menusRouter(group, handler.NewMenusHandler())
	})
}

func menusRouter(group *gin.RouterGroup, h handler.MenusHandler) {
	g := group.Group("/menus")

	// JWT authentication reference: https://go-sponge.com/component/transport/gin.html#jwt-authorization-middleware

	// All the following routes use jwt authentication, you also can use middleware.Auth(middleware.WithExtraVerify(fn))
	//g.Use(middleware.Auth())

	// If jwt authentication is not required for all routes, authentication middleware can be added
	// separately for only certain routes. In this case, g.Use(middleware.Auth()) above should not be used.

	g.POST("/", h.Create)          // [post] /api/menus
	g.DELETE("/:id", h.DeleteByID) // [delete] /api/menus/:id
	g.PUT("/:id", h.UpdateByID)    // [put] /api/menus/:id
	g.GET("/:id", h.GetByID)       // [get] /api/menus/:id
	g.POST("/list", h.List)        // [post] /api/menus/list
}
