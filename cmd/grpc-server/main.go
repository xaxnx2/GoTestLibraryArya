package main

import (
	helper "Grpctest/Helper"
	repository "Grpctest/Repository"
	service "Grpctest/Service"

	config "Grpctest/db"
	"Grpctest/proto"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	cfg := config.LoadConfig()

	db, err := config.NewDBConnection(cfg)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	userRepo := repository.NewUserRepo(db)
	bookRepo := repository.NewBookRepo(db)
	borrowRepo := repository.NewBorrowRepo(db)

	jwtManager := helper.NewAuthService(cfg.JWTSecret)

	authService := service.NewUserServ(userRepo, jwtManager)
	bookService := service.NewBookServ(bookRepo)
	borrowService := service.NewBorrowServ(borrowRepo)
	grpcServer := grpc.NewServer()

	proto.RegisterBooksServer(grpcServer, bookService)
	proto.RegisterBorrowServiceServer(grpcServer, borrowService)
	proto.RegisterAuthServiceServer(grpcServer, authService)
	listener, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen on port %s: %v", cfg.GRPCPort, err)
	}

	log.Printf("gRPC server listening on :%s", cfg.GRPCPort)
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("failed to serve gRPC: %v", err)
	}
}
