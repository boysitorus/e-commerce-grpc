package main

import (
	"context"
	"github.com/boysitorus/e-commerce-grpc/internal/grpcmiddleware"
	"github.com/boysitorus/e-commerce-grpc/internal/handler"
	"github.com/boysitorus/e-commerce-grpc/internal/repository"
	"github.com/boysitorus/e-commerce-grpc/internal/service"
	"github.com/boysitorus/e-commerce-grpc/pb/auth"
	"github.com/boysitorus/e-commerce-grpc/pkg/database"
	"github.com/joho/godotenv"
	gocache "github.com/patrickmn/go-cache"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"os"
	"time"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		log.Panicf("Error loading .env file")
	}

	list, err := net.Listen("tcp", ":8080")

	if err != nil {
		log.Panicf("Error while listening: %v", err)
	}

	db := database.ConnectDB(ctx, os.Getenv("DB_URI"))
	log.Println("Database connected Successfully")

	cacheService := gocache.New(time.Hour*24, time.Hour)

	authMiddleware := grpcmiddleware.NewAuthMiddleware(cacheService)

	authRepository := repository.NewAuthRepository(db)
	authService := service.NewAuthService(authRepository, cacheService)
	authHandler := handler.NewAuthHandler(authService)

	serv := grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcmiddleware.ErrorMiddleware,
			authMiddleware.Middleware,
		),
	)

	auth.RegisterAuthServiceServer(serv, authHandler)

	if os.Getenv("ENVIRONMENT") == "dev" {
		reflection.Register(serv)
		log.Println("Running in development mode... Reflection is registered")
	}

	log.Println("Server is running on :8080 port")
	if err := serv.Serve(list); err != nil {
		log.Panicf("Error while serving: %v", err)
	}
}
