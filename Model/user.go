package model

type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserInfoResponse struct {
	UserID int    `json:"user_id"`
	Email  string `json:"email"`
}
