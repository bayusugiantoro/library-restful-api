package middlewares

import (
	"net/http"
	"strings"

	"library-restful-api/config"
	"library-restful-api/internal/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(header, "Bearer ") {
			utils.JSONErrorResponse(c, http.StatusUnauthorized, "missing or invalid Authorization header")
			return
		}
		tokenString := strings.TrimPrefix(header, "Bearer ")
		secret := config.AppConfig.GetString("JWT_SECRET")
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			utils.JSONErrorResponse(c, http.StatusUnauthorized, "invalid token")
			return
		}
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			utils.JSONErrorResponse(c, http.StatusUnauthorized, "invalid token claims")
			return
		}
		c.Set("user_id", claims["user_id"])
		c.Set("username", claims["username"])
		c.Set("role", claims["role"])
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "admin" {
			utils.JSONErrorResponse(c, http.StatusForbidden, "only admin can access")
			return
		}
		c.Next()
	}
}

func UserOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("role")
		if !exists || role != "user" {
			utils.JSONErrorResponse(c, http.StatusForbidden, "only users can access")
			return
		}
		c.Next()
	}
} 