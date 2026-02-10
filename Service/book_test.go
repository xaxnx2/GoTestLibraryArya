package service_test

import (
	model "Grpctest/Model"
	"Grpctest/Repository/mocks"
	service "Grpctest/Service"
	"Grpctest/proto"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestServiceBook_CreateBooks(t *testing.T) {
	mockRepo := new(mocks.BookRepo)
	svc := service.NewBookServ(mockRepo) // Use your constructor
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		now := time.Now()
		req := &proto.Book{
			Title:         "Go Programming",
			Author:        "John Doe",
			PublishedDate: timestamppb.New(now),
			Status:        "Available",
		}

		// What we expect the repo to receive and return
		expectedModel := model.Books{
			Title:         req.Title,
			Author:        req.Author,
			PublishedDate: now.Truncate(time.Microsecond), // Match precision if needed
			Status:        req.Status,
		}

		mockRepo.On("CreateBooks", ctx, mock.Anything).Return(expectedModel, nil).Once()

		resp, err := svc.CreateBooks(ctx, req)

		assert.NoError(t, err)
		assert.Equal(t, req.Title, resp.Title)
		assert.Equal(t, req.Author, resp.Author)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Validation Failure - Missing Title", func(t *testing.T) {
		req := &proto.Book{Author: "Only Author"}

		resp, err := svc.CreateBooks(ctx, req)

		assert.Nil(t, resp)
		assert.Error(t, err)
		st, ok := status.FromError(err)
		assert.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})
}

func TestServiceBook_GetBooks(t *testing.T) {
	mockRepo := new(mocks.BookRepo)
	svc := service.NewBookServ(mockRepo)
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		dbBooks := []model.Books{
			{ID: 1, Title: "Book 1", Author: "Author 1", PublishedDate: time.Now()},
			{ID: 2, Title: "Book 2", Author: "Author 2", PublishedDate: time.Now()},
		}

		mockRepo.On("GetBooks").Return(dbBooks, nil).Once()

		resp, err := svc.GetBooks(ctx, &proto.Empty{})

		assert.NoError(t, err)
		assert.Len(t, resp.Books, 2)
		assert.Equal(t, dbBooks[0].Title, resp.Books[0].Title)
		assert.Equal(t, dbBooks[1].ID, resp.Books[1].Id)
		mockRepo.AssertExpectations(t)
	})

	t.Run("Repo Error", func(t *testing.T) {
		mockRepo.On("GetBooks").Return(nil, errors.New("db error")).Once()

		resp, err := svc.GetBooks(ctx, &proto.Empty{})

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "db error", err.Error())
	})
}
