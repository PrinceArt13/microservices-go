package main

import (
	"auth-service/auth-service/handlers"
	models "auth-service/models"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Fatal("No .env file found")
	}
}

func main() {

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASS"), os.Getenv("DB_NAME"), os.Getenv("DB_PORT"))
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Не удалось подключиться к БД")
	}

	db.AutoMigrate(&models.User{})

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Маршруты
	e.POST("/register", handlers.Register(db))
	e.POST("/login", handlers.Login(db))

	log.Println("Auth Service запущен на :8081")
	e.Start(":8081")
}
