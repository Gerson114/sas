package middlewares

import (
	"fmt"
	"nome-do-projeto/jwt/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(401, gin.H{"error": "token não enviado"})
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("método de assinatura inesperado")
			}
			return utils.SecretKey, nil
		})

		if err != nil {
			c.JSON(401, gin.H{"error": "token inválido"})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// 👇 pega dados do token
			c.Set("user_id", claims["user_id"])
			c.Set("role", claims["role"])

			c.Next()
		} else {
			c.JSON(401, gin.H{"error": "token inválido ou expirado"})
			c.Abort()
			return
		}
	}
}
