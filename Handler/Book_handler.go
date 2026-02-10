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

type BookHandler struct {
	client proto.BooksClient
}

func NewBookHand(client proto.BooksClient) BookHandler {
	return BookHandler{
		client: client,
	}
}

func (h *BookHandler) CreateBooks(c echo.Context) error {
	var req model.Books
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	ctx := context.TODO()

	// Call gRPC
	resp, err := h.client.CreateBooks(ctx, &proto.Book{
		Title:         req.Title,
		Author:        req.Author,
		PublishedDate: timestamppb.New(req.PublishedDate),
		Status:        req.Status,
	})
	if err != nil {
		return helper.HandleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"messeage": "created new book",
		"data":     resp,
	})
}

func (h *BookHandler) GetBooks(c echo.Context) error {

	ctx := context.TODO()

	// Call gRPC
	resp, err := h.client.GetBooks(ctx, &proto.Empty{})
	if err != nil {
		return helper.HandleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"messeage": "Get book succes",
		"data":     resp,
	})
}
