package service_test

import (
	model "Grpctest/Model"
	"Grpctest/Repository/mocks"
	service "Grpctest/Service"
	"Grpctest/proto"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestServiceBorrow_CreateBorrowed(t *testing.T) {
	mockRepo := new(mocks.BorrowRepo)
	svc := service.NewBorrowServ(mockRepo)
	ctx := context.Background()

	t.Run("Success", func(t *testing.T) {
		now := time.Now()
		// 1. Prepare the gRPC Request
		req := &proto.BorrowedBooks{
			Book_Id:    101,
			User_ID:    202,
			BorrowDate: timestamppb.New(now),
			ReturnDate: timestamppb.New(now.AddDate(0, 0, 7)), // 7 days later
		}

		// 2. Define what the Repo expects (model.BorrowedBooks)
		// Note: The fields must match what your Service actually sends to the Repo
		mockRepo.On("CreateBorrowed", ctx, mock.MatchedBy(func(b model.BorrowedBooks) bool {
			return b.Book_ID == 101 && b.User_ID == 202
		})).Return(nil).Once()

		// 3. Execute
		resp, err := svc.CreateBorrowed(ctx, req)

		// 4. Assertions
		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, int64(101), resp.Book_Id)
		mockRepo.AssertExpectations(t)
	})
}
