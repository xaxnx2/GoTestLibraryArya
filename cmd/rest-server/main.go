package main

import (
	"Grpctest/Handler"
	helper "Grpctest/Helper"
	config "Grpctest/db"
	"Grpctest/proto"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	echomw "github.com/labstack/echo/v4/middleware"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	cfg := config.LoadConfig()

	grpcConn, err := grpc.Dial("localhost:"+cfg.GRPCPort, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to gRPC server: %v", err)
	}

	authClient := proto.NewAuthServiceClient(grpcConn)
	bookClient := proto.NewBooksClient(grpcConn)
	borrowClient := proto.NewBorrowServiceClient(grpcConn)

	authHandler := Handler.NewHandHand(authClient)
	bookHandler := Handler.NewBookHand(bookClient)
	borrowHandler := Handler.NewBorrowHand(borrowClient)

	authService := helper.NewAuthService("test")

	e := echo.New()
	e.Use(echomw.Logger())
	e.Use(echomw.Recover())

	// e.GET("/health", func(c echo.Context) error {
	// 	return c.String(http.StatusOK, "ok")
	// })

	e.POST("/auth/login", authHandler.Login)
	e.POST("/auth/register", authHandler.Register)

	protected := e.Group("")
	protected.Use(authService.JWTMiddleware())
	protected.POST("/books", bookHandler.CreateBooks)
	protected.GET("/books", bookHandler.GetBooks)

	protected.POST("/borrow", borrowHandler.CreateBorrowed)

	log.Printf("REST server listening on :%s", cfg.RESTPort)
	if err := e.Start(":" + cfg.RESTPort); err != nil && err != http.ErrServerClosed {
		log.Fatalf("failed to start REST server: %v", err)
	}
}
