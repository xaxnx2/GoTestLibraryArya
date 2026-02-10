package service

import (
	model "Grpctest/Model"
	repository "Grpctest/Repository"
	"Grpctest/proto"
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BorrowService interface {
	proto.BorrowServiceServer
	CreateBorrowed(ctx context.Context, req *proto.BorrowedBooks) (*proto.BorrowedBooks, error)
	UpdateBorrowed(ctx context.Context, req *proto.BorrowedBooks) (*proto.BorrowedBooks, error)
}

type ServiceBorrow struct {
	repo repository.BorrowRepo
	proto.UnimplementedBorrowServiceServer
}

func NewBorrowServ(repo repository.BorrowRepo) BorrowService {
	return &ServiceBorrow{
		repo: repo,
	}
}

func (s *ServiceBorrow) CreateBorrowed(ctx context.Context, req *proto.BorrowedBooks) (*proto.BorrowedBooks, error) {
	if req.BorrowDate.String() == "" || req.ReturnDate.String() == "" {
		return nil, status.Error(codes.InvalidArgument, "return and borrow are required")
	}
	borrow := model.BorrowedBooks{
		Book_ID:      req.Book_Id,
		User_ID:      req.User_ID,
		BorrowedDate: req.BorrowDate.AsTime(),
		ReturnDate:   req.BorrowDate.AsTime(),
	}

	err := s.repo.CreateBorrowed(ctx, borrow)
	if err != nil {
		return nil, err
	}
	return &proto.BorrowedBooks{
		Book_Id:    borrow.Book_ID,
		User_ID:    borrow.User_ID,
		BorrowDate: req.BorrowDate,
		ReturnDate: req.ReturnDate,
	}, nil
}

func (s *ServiceBorrow) UpdateBorrowed(ctx context.Context, req *proto.BorrowedBooks) (*proto.BorrowedBooks, error) {
	if req.BorrowDate.String() == "" || req.ReturnDate.String() == "" {
		return nil, status.Error(codes.InvalidArgument, "return and borrow are required")
	}
	borrow := model.BorrowedBooks{
		Book_ID:      req.Book_Id,
		User_ID:      req.User_ID,
		BorrowedDate: req.BorrowDate.AsTime(),
		ReturnDate:   req.BorrowDate.AsTime(),
	}

	err := s.repo.UpdateBorrowed(ctx, borrow)
	if err != nil {
		return nil, err
	}
	return &proto.BorrowedBooks{
		Book_Id:    borrow.Book_ID,
		User_ID:    borrow.User_ID,
		BorrowDate: req.BorrowDate,
		ReturnDate: req.ReturnDate,
	}, nil
}
