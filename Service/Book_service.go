package service

import (
	model "Grpctest/Model"
	repository "Grpctest/Repository"
	"Grpctest/proto"

	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type BookService interface {
	proto.BooksServer
	GetBooks(ctx context.Context, req *proto.Empty) (*proto.BookList, error)
	CreateBooks(ctx context.Context, req *proto.Book) (*proto.Book, error)
}

type ServiceBook struct {
	repo repository.BookRepo
	proto.UnimplementedBooksServer
}

func NewBookServ(repo repository.BookRepo) BookService {
	return &ServiceBook{
		repo: repo,
	}
}

func (s *ServiceBook) CreateBooks(ctx context.Context, req *proto.Book) (*proto.Book, error) {
	if req.Title == "" || req.Author == "" {
		return nil, status.Error(codes.InvalidArgument, "title and author are required")
	}
	book := model.Books{
		Title:         req.Title,
		Author:        req.Author,
		PublishedDate: req.PublishedDate.AsTime(),
		Status:        req.Status,
	}

	book, err := s.repo.CreateBooks(ctx, book)
	if err != nil {
		return nil, err
	}
	return &proto.Book{
		Title:  book.Title,
		Author: book.Author,
	}, nil
}

func (s *ServiceBook) GetBooks(ctx context.Context, req *proto.Empty) (*proto.BookList, error) {

	book, err := s.repo.GetBooks()
	if err != nil {
		return nil, err
	}
	var protoBooks []*proto.Book
	for _, b := range book {
		p := &proto.Book{
			Id:            b.ID,
			Title:         b.Title,
			Author:        b.Author,
			Status:        b.Status,
			PublishedDate: timestamppb.New(b.PublishedDate),
		}
		protoBooks = append(protoBooks, p)
	}
	return &proto.BookList{
		Books: protoBooks,
	}, nil
}
