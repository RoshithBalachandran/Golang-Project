package middleware

import (
	"car-service/tokens"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

//middleware 
func AuthMid(allowedRoles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		const prefix = "Bearer "

		if !strings.HasPrefix(authHeader, prefix) {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing or malformed"})
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, prefix)
		claims := &tokens.Claims{}

		// Parse and validate token
		tokenObj, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
			return tokens.SECRET_KEY, nil
		})

		if err != nil || tokenObj == nil || !tokenObj.Valid {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error":   "Invalid or expired token",
				"details": err.Error(),
			})
			return
		}

		
		// Role verification
		roleAllowed := false
		for _, val := range allowedRoles {
			if strings.EqualFold(claims.Role, val) {
				roleAllowed = true
				break
			}
		}

		if !roleAllowed {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "No permission granted"})
			return
		}

		// Pass user data to context
		ctx.Set("user_id", claims.UserID)
		ctx.Set("role", claims.Role)
		ctx.Next()
	}
}
