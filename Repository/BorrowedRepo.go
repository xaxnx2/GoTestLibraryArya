package repository

import (
	model "Grpctest/Model"
	"context"
	"database/sql"
)

// service BorrowService {
//   rpc CreateBorrowed(BorrowedList) returns (BorrowedList);
//   rpc UpdateBorrowed(BorrowedList) returns (BorrowedList);
// }

type BorrowRepo interface {
	CreateBorrowed(ctx context.Context, borrow model.BorrowedBooks) error
	UpdateBorrowed(ctx context.Context, borrow model.BorrowedBooks) error
}

type MysqlBorrowRepository struct {
	db *sql.DB
}

func NewBorrowRepo(db *sql.DB) BorrowRepo {
	return &MysqlBorrowRepository{
		db: db,
	}
}

func (r *MysqlBorrowRepository) CreateBorrowed(ctx context.Context, borrow model.BorrowedBooks) error {
	query := `INSERT INTO borrowed (book_id, user_id, borrow_date, return_date) VALUES (?, ?, ?, ?)`

	_, err := r.db.Exec(query, borrow.Book_ID, borrow.User_ID, borrow.BorrowedDate, borrow.ReturnDate)
	if err != nil {
		return err
	}

	return nil
}

func (r *MysqlBorrowRepository) UpdateBorrowed(ctx context.Context, borrow model.BorrowedBooks) error {
	query := `UPDATE borrowed SET status = 'AVAILABEL' WHERE return_date < NOW() AND status = 'BORROWED'`

	_, err := r.db.Exec(query, borrow.Book_ID, borrow.User_ID, borrow.BorrowedDate, borrow.ReturnDate)
	if err != nil {
		return err
	}

	return nil
}
