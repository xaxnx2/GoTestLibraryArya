package repository

import (
	model "Grpctest/Model"
	"context"
	"database/sql"
)

type UserRepo interface {
	CreateUser(ctx context.Context, u model.User) error
	GetByID(ctx context.Context, id int64) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
}

type MysqlUserRepository struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) UserRepo {
	return &MysqlUserRepository{
		db: db,
	}
}

func (r *MysqlUserRepository) CreateUser(ctx context.Context, u model.User) error {

	query := `INSERT INTO users (username, password) VALUES (?, ?)`

	result, err := r.db.ExecContext(ctx, query, u.Username, u.Password)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	u.ID = id
	return nil
}

func (r *MysqlUserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	query := `SELECT id, username, password FROM users WHERE id = ?`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *MysqlUserRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `SELECT id, username, password FROM users WHERE username = ?`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
