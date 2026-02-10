package Handler

import (
	helper "Grpctest/Helper"
	"Grpctest/proto"
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	authclient proto.AuthServiceClient
}

func NewHandHand(authclient proto.AuthServiceClient) *AuthHandler {
	return &AuthHandler{
		authclient: authclient,
	}
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	ctx := context.TODO()

	// Call gRPC
	resp, err := h.authclient.Login(ctx, &proto.LoginRequest{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return helper.HandleGRPCError(c, err)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"token": resp.Token,
	})
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
	}

	ctx, cancel := context.WithTimeout(c.Request().Context(), 10*time.Second)
	defer cancel()

	// Call gRPC
	resp, err := h.authclient.Register(ctx, &proto.RegisterRequest{
		Username: req.Username,
		Password: req.Password,
	})
	if err != nil {
		return helper.HandleGRPCError(c, err)
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": resp.Message,
		"user": map[string]interface{}{
			"id":       resp.User.Id,
			"username": resp.User.Username,
		},
	})
}
