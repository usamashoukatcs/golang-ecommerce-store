package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/golang-ecommerce-store/helper"
)

func Authenicate() gin.HandlerFunc {
	return func(c *gin.Context) {

		clientToken, err := c.Cookie("token")

		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization required"})
			c.Abort()
			return
		}

		claims, msg := helper.ValidateToken(clientToken)

		if msg != "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": msg})
			c.Abort()
			return
		}

		c.Set("email", claims.Email)
		c.Set("uid", claims.Uid)

		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		email := strings.ToLower(c.GetString("email"))

		for _, admin := range strings.Split(os.Getenv("ADMIN_EMAILS"), ",") {
			if a := strings.ToLower(strings.TrimSpace(admin)); a != "" && a == email {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Admin access required"})
		c.Abort()
	}
}
