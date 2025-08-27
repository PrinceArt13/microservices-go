package handlers

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gorm.io/gorm"

	models "auth-service/models"
	pb "auth-service/proto"
	rabbitMQ "auth-service/shared"
)

func Register(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		type Request struct {
			Username string `json:"username" validate:"required,min=3"`
			Password string `json:"password" validate:"required,min=3"`
		}

		var req Request
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Неверный ввод"})
		}

		if req.Username == "" || req.Password == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "Имя пользователя и пароль обязательны"})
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
		_, err = client.GetUserByUsername(context.Background(), &pb.GetUserByUsernameRequest{
			Username: req.Username,
		})

		if err == nil {
			return c.JSON(http.StatusConflict, map[string]string{"error": "Пользователь уже существует"})
		}

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("Ошибка хэширования пароля: %v", err)
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"error": "Не удалось захэшировать пароль",
			})
		}

		user := models.User{
			Username: req.Username,
			Password: string(hashedPassword),
		}

		result := db.Create(&user)
		if result.Error != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Ошибка создания пользователя"})
		}

		rabbitMQ.PublishUserCreated(req.Username)

		return c.JSON(http.StatusCreated, map[string]string{
			"message":  "Пользователь успешно зарегистрирован",
			"username": req.Username,
		})
	}
}
