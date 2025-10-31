package handlers

import (
	"strings"

	"go-rest-api/internal/response"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, response.ErrTokenRequired, nil)
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			response.Error(c, response.ErrInvalidTokenFormat, nil)
			c.Abort()
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})

		if err != nil {
			if strings.Contains(err.Error(), "expired") {
				response.Error(c, response.ErrTokenExpired, err)
			} else {
				response.Error(c, response.ErrTokenInvalid, err)
			}
			c.Abort()
			return
		}

		if !token.Valid {
			response.Error(c, response.ErrTokenInvalid, nil)
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			response.Error(c, response.ErrTokenInvalid, nil)
			c.Abort()
			return
		}

		// Type assertion yang lebih aman
		if userID, exists := claims["user_id"]; exists {
			if id, ok := userID.(float64); ok {
				c.Set("userID", uint(id))
			}
		}

		if email, exists := claims["email"]; exists {
			if e, ok := email.(string); ok {
				c.Set("userEmail", e)
			}
		}

		if role, exists := claims["role"]; exists {
			if r, ok := role.(string); ok {
				c.Set("userRole", r)
			}
		}

		c.Next()
	}
}

func RBACMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")
		if !exists {
			response.Error(c, response.ErrUnauthorized, nil)
			c.Abort()
			return
		}

		role, ok := userRole.(string)
		if !ok {
			response.Error(c, response.ErrUnauthorized, nil)
			c.Abort()
			return
		}

		if role != requiredRole {
			response.Error(c, response.ErrInsufficientPermissions, nil)
			c.Abort()
			return
		}

		c.Next()
	}
}
