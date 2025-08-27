package userHandler

import (
	models "auth-service/models"
	"net/http"

	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
)

func GetUsers(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		var users []models.User
		db.Find(&users)

		usersDTO := make([]models.UserProfile, len(users))
		for i, u := range users {
			usersDTO[i] = models.UserToDTO(u)
		}

		return c.JSON(http.StatusOK, usersDTO)
	}
}

func GetUser(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")

		var user models.User
		if err := db.First(&user, id).Error; err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Пользователь не найден"})
		}

		return c.JSON(http.StatusOK, user)
	}
}

// func CreateUser/UpdateUser

func DeleteUser(db *gorm.DB) echo.HandlerFunc {
	return func(c echo.Context) error {
		id := c.Param("id")

		var user models.User
		if err := db.First(&user, id).Error; err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Пользователь не найден"})
		}

		db.Delete(&user)

		return c.JSON(http.StatusOK, map[string]string{"message": "Пользователь успешно удалён"})
	}
}
