package model

import (
	"time"
)

/*
	Tabel Books:

	   ID (UUID): Identifikasi unik buku.
	   Title (String): Judul buku.
	   Author (String): Penulis buku.
	   PublishedDate (Timestamp): Tanggal terbit buku.
	   Status (String): Status buku (Available, Borrowed).
	   UserID (UUID): ID pengguna yang meminjam buku.

Tabel BorrowedBooks:

	ID (UUID): Identifikasi unik peminjaman.
	BookID (UUID): ID buku yang dipinjam.
	UserID (UUID): ID pengguna yang meminjam.
	BorrowedDate (Timestamp): Tanggal peminjaman.
	ReturnDate (Timestamp): Tanggal pengembalian (null jika belum dikembalikan).
*/
type Books struct {
	ID            int64     `json:"id"`
	Title         string    `json:"title"`
	Author        string    `json:"author"`
	PublishedDate time.Time `json:"publish_date"`
	Status        string    `json:"status"`
}

type BorrowedBooks struct {
	ID           int64     `json:"id"`
	Book_ID      int64     `json:"book_id"`
	User_ID      int64     `json:"user_id"`
	BorrowedDate time.Time `json:"borrowed_date"`
	ReturnDate   time.Time `json:"return_date"`
}
