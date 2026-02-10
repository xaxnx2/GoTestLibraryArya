package Handler

import (
	helper "Grpctest/Helper"
	model "Grpctest/Model"
	"Grpctest/proto"
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type BorrowHandler struct {
	client proto.BorrowServiceClient
}

func NewBorrowHand(client proto.BorrowServiceClient) BorrowHandler {
	return BorrowHandler{
		client: client,
	}
}

func (h *BorrowHandler) CreateBorrowed(c echo.Context) error {
	var req model.BorrowedBooks
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	ctx := context.TODO()

	resp, err := h.client.CreateBorrowed(ctx, &proto.BorrowedBooks{
		Book_Id:    req.Book_ID,
		User_ID:    req.User_ID,
		BorrowDate: timestamppb.New(req.BorrowedDate),
		ReturnDate: timestamppb.New(req.ReturnDate),
	})
	if err != nil {
		return helper.HandleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"messeage": "created new book",
		"data":     resp,
	})
}

func (h *BorrowHandler) UpdateBorrowed(c echo.Context) error {
	var req model.BorrowedBooks
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	ctx := context.TODO()

	resp, err := h.client.UpdateBorrowed(ctx, &proto.BorrowedBooks{
		Book_Id:    req.Book_ID,
		User_ID:    req.User_ID,
		BorrowDate: timestamppb.New(req.BorrowedDate),
		ReturnDate: timestamppb.New(req.ReturnDate),
	})
	if err != nil {
		return helper.HandleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"messeage": "created new book",
		"data":     resp,
	})
}
