package main

import (
	models "auth-service/models"
	jwtMiddleware "auth-service/user-service/jwt-middleware"
	userHandler "auth-service/user-service/routes"
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	pb "auth-service/proto"
)

func init() {
	// loads values from .env into the system
	if err := godotenv.Load(); err != nil {
		log.Fatal("No .env file found")
	}
}

type UserGRPCServer struct {
	pb.UnimplementedUserServiceServer
	DB *gorm.DB
}

func (s *UserGRPCServer) GetUserByUsername(ctx context.Context, req *pb.GetUserByUsernameRequest) (*pb.UserResponse, error) {
	var user models.User
	if err := s.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		return nil, status.Error(codes.NotFound, "User not found")
	}

	return &pb.UserResponse{
		Id:       uint32(user.ID),
		Username: user.Username,
		Password: user.Password,
	}, nil
}

func startGRPCServer(db *gorm.DB) {
	lis, err := net.Listen("tcp", ":9000")
	if err != nil {
		log.Fatalf("gRPC не может слушать: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterUserServiceServer(grpcServer, &UserGRPCServer{DB: db})

	log.Println("gRPC сервер запущен на :9000")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("gRPC ошибка: %v", err)
	}
}

func main() {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASS"), os.Getenv("DB_NAME"), os.Getenv("DB_PORT")) //dbname?
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Не удалось подключиться к БД")
	}
	db.AutoMigrate(&models.User{})

	go startGRPCServer(db)

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	r := e.Group("/users")
	r.Use(jwtMiddleware.JwtMiddleware) // Middleware проверки JWT
	r.GET("", userHandler.GetUsers(db))
	r.GET("/:id", userHandler.GetUser(db))
	//r.POST("", createUser)
	//r.PUT("/:id", updateUser)
	r.DELETE("/:id", userHandler.DeleteUser(db))

	log.Println("User Service запущен на :8082")
	e.Start(":8082")
}
