package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/go-dev-frame/sponge/pkg/gin/middleware"
	"github.com/go-dev-frame/sponge/pkg/gin/response"
)

// AuthMiddleware validates bearer tokens for /api routes with a small whitelist.
func AuthMiddleware() gin.HandlerFunc {
	whitelist := map[string]struct{}{
		"/api/auth/login":   {},
		"/api/auth/refresh": {},
		"/api/auth/logout":  {},
		"/api/auth/codes":   {},
	}

	return func(c *gin.Context) {
		if _, ok := whitelist[c.Request.URL.Path]; ok {
			c.Next()
			return
		}

		token := extractBearerToken(c.GetHeader("Authorization"))
		if token == "" {
			response.Output(c, http.StatusUnauthorized)
			c.Abort()
			return
		}

		ctx := middleware.WrapCtx(c)
		payload, err := loadToken(ctx, token)
		if err != nil {
			response.Output(c, http.StatusInternalServerError)
			c.Abort()
			return
		}
		if payload == nil {
			response.Output(c, http.StatusUnauthorized)
			c.Abort()
			return
		}

		c.Next()
	}
}
