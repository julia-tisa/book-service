package postgres

import (
	"book-service/internal/entities"
	"context"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type BookRepository struct {
	db *sqlx.DB
}

func NewBookRepository(db *sqlx.DB) *BookRepository {
	return &BookRepository{
		db: db,
	}
}

func (r *BookRepository) Create(ctx context.Context, book *entities.Book) error {
	const query = `
		INSERT INTO book (id, title, author, year, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		book.ID,
		book.Title,
		book.Author,
		book.Year,
		book.CreatedAt,
		book.UpdatedAt,
	)

	if err != nil {

		return err
	}
	return nil

}

func (r *BookRepository) GetAll(ctx context.Context) ([]entities.Book, error) {
	var books []entities.Book

	const query = `
	SELECT id, title, author, year, created_at, updated_at
	FROM book
	ORDER BY created_at DESC`

	err := r.db.SelectContext(ctx, &books, query)

	if err != nil {
		return nil, err
	}

	return books, nil
}

func (r *BookRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Book, error) {
	var book entities.Book

	const query = `
	SELECT id, title, author, year, created_at, updated_at
	FROM book
	WHERE id = $1`

	err := r.db.GetContext(ctx, &book, query, id)

	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *BookRepository) Update(ctx context.Context, book *entities.Book) error {
	const query = `
	UPDATE book
	SET title = $1, author = $2, year = $3, updated_at = $4
	WHERE id = $5
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		book.Title,
		book.Author,
		book.Year,
		book.UpdatedAt,
		book.ID,
	)

	if err != nil {
		return err
	}
	return nil
}

func (r *BookRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM book WHERE id = $1`

	_, err := r.db.ExecContext(ctx, query, id)

	if err != nil {
		return err
	}
	return nil
}
