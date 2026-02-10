package repository

import (
	model "Grpctest/Model"
	"context"
	"database/sql"
)

type BookRepo interface {
	GetBooks() ([]model.Books, error)
	CreateBooks(ctx context.Context, book model.Books) (model.Books, error)
}

type MysqlBookRepository struct {
	db *sql.DB
}

func NewBookRepo(db *sql.DB) BookRepo {
	return &MysqlBookRepository{
		db: db,
	}
}

func (r *MysqlBookRepository) GetBooks() ([]model.Books, error) {
	var books []model.Books
	query := `SELECT * FROM books`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var b model.Books
		err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.PublishedDate, &b.Status)
		if err != nil {
			return nil, err
		}
		books = append(books, b)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return books, nil
}

func (r *MysqlBookRepository) CreateBooks(ctx context.Context, book model.Books) (model.Books, error) {

	query := `INSERT INTO books (title, author, published_date, status) VALUES (?, ?, ?, ?)`

	_, err := r.db.Exec(query, book.Title, book.Author, book.PublishedDate, book.Status)
	if err != nil {
		return model.Books{}, err
	}

	return book, nil
}
