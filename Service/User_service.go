package service

import (
	helper "Grpctest/Helper"
	model "Grpctest/Model"
	repository "Grpctest/Repository"
	"Grpctest/proto"
	"context"
	"database/sql"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserService interface {
	proto.AuthServiceServer
	Register(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error)
	Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error)
}

type ServiceUser struct {
	serv repository.UserRepo
	proto.UnimplementedAuthServiceServer
	// UserService service.ServiceUser // Interface for your service layer
	jwtManager *helper.AuthService
}

func NewUserServ(repo repository.UserRepo, jwt *helper.AuthService) UserService {
	return &ServiceUser{
		serv:       repo,
		jwtManager: jwt,
	}
}

func (s *ServiceUser) Register(ctx context.Context, req *proto.RegisterRequest) (*proto.RegisterResponse, error) {
	if req.Username == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "username and password are required")
	}

	existingUser, _ := s.serv.GetByUsername(ctx, req.Username)
	if existingUser != nil {
		return nil, status.Error(codes.AlreadyExists, "username already exists")
	}

	Password, err := helper.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}
	user := model.User{
		Username: req.Username,
		Password: Password,
	}
	err = s.serv.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}
	return &proto.RegisterResponse{
		User: &proto.User{
			Id:       user.ID,
			Username: user.Username,
		},
		Message: "User registered successfully",
	}, nil
}

func (s *ServiceUser) Login(ctx context.Context, req *proto.LoginRequest) (*proto.LoginResponse, error) {

	if req.Username == "" || req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "username and password are required")
	}

	User, err := s.serv.GetByUsername(ctx, req.Username)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, status.Error(codes.NotFound, "invalid username or password")
		}
		log.Printf("Error getting user: %v", err)
		return nil, status.Error(codes.Internal, "failed to get user")
	}
	if helper.VerifyPassword(User.Password, req.Password) {
		return nil, status.Error(codes.Unauthenticated, "invalid username or password")
	}

	token, err := s.jwtManager.GenerateToken(int(User.ID), req.Username)
	if err != nil {
		log.Printf("Error generating token: %v", err)
		return nil, status.Error(codes.Internal, "failed to generate token")
	}
	return &proto.LoginResponse{
		Token: token,
	}, nil
}
