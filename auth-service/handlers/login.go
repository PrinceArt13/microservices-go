package handlers

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gorm.io/gorm"

	pb "auth-service/proto"
	rabbitMQ "auth-service/shared"
)

func Login(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		type Request struct {
			Username string `json:"username" validate:"required"`
			Password string `json:"password" validate:"required"`
		}

		var req Request
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request"})
		}

		userServiceAddr := os.Getenv("USER_SERVICE_GRPC")
		if userServiceAddr == "" {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "USER_SERVICE_GRPC не существует"})
		}

		conn, err := grpc.NewClient(userServiceAddr, grpc.WithTransportCredentials(insecure.NewCredentials())) //grpc.insecure
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Невозможно подключиться к User Service"})
		}
		defer conn.Close()

		client := pb.NewUserServiceClient(conn)
		resp, err := client.GetUserByUsername(context.Background(), &pb.GetUserByUsernameRequest{
			Username: req.Username,
		})

		log.Println("userlogin:", resp) ////

		if err != nil {
			return c.JSON(http.StatusConflict, map[string]string{"error": "Пользователь уже существует"})
		}

		if result := bcrypt.CompareHashAndPassword([]byte(resp.Password), []byte(req.Password)); result != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Неверный пароль"})
		}

		var secret, secretExists = os.LookupEnv("JWT_SECRET")
		if !secretExists {
			log.Fatal("JWT_SECRET не существует")
		}
		var jwtSecret = []byte(secret)

		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": resp.Id,
			"exp": time.Now().Add(time.Hour * 72).Unix(),
		})

		tokenString, err := token.SignedString(jwtSecret)
		if err != nil {
			return c.JSON(500, map[string]string{"error": "Ошибка генерации токена"})
		}

		rabbitMQ.PublishUserLogined(req.Username)

		return c.JSON(http.StatusOK, map[string]string{
			"token": tokenString,
		})
	}
}
