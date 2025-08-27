package jwtMiddleware

import (
	"log"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func JwtMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	var secret, secretExists = os.LookupEnv("JWT_SECRET")
	if !secretExists {
		log.Fatal("JWT_SECRET is not exists")
	}
	var jwtSecret = []byte(secret)

	return func(c echo.Context) error {
		tokenString := c.Request().Header.Get("Authorization")
		if tokenString == "" {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Требуется авторизация"})
		}

		// Убираем "Bearer "
		if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
			tokenString = tokenString[7:]
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Неверный токен"})
		}

		//вернуть userid
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Неверные claims"})
		}

		// Сохраняем userID в контексте
		c.Set("userID", uint(claims["sub"].(float64)))

		return next(c)
	}
}
