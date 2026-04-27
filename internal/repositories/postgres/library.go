package postgres

import (
	"book-service/internal/entities"
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type LibraryRepository struct {
	db *sqlx.DB
}

func NewLibraryRepository(db *sqlx.DB) *LibraryRepository {
	return &LibraryRepository{
		db: db,
	}
}

func (r *LibraryRepository) Create(ctx context.Context, library *entities.Library) error {
	tx, err := r.db.BeginTxx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	var ownerExists bool

	const checkOwnerQuery = `
		SELECT EXISTS(
			SELECT 1
			FROM users
			WHERE id = $1
		)
	`

	if err := tx.GetContext(ctx, &ownerExists, checkOwnerQuery, library.OwnerID); err != nil {
		return err
	}

	if !ownerExists {
		return errors.New("owner not found")
	}

	const query = `
		INSERT INTO libraries (id, owner_id, name, description, is_private, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err = tx.ExecContext(
		ctx,
		query,
		library.ID,
		library.OwnerID,
		library.Name,
		library.Description,
		library.IsPrivate,
		library.CreatedAt,
	)

	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *LibraryRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Library, error) {
	var library entities.Library

	const query = `
		SELECT id, owner_id, name, description, is_private, created_at
		FROM libraries
		WHERE id = $1
	`

	err := r.db.GetContext(ctx, &library, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("library not found")
		}

		return nil, err
	}

	return &library, nil
}

func (r *LibraryRepository) GetByOwnerID(ctx context.Context, ownerID uuid.UUID) ([]entities.Library, error) {
	libraries := make([]entities.Library, 0)

	const query = `
		SELECT id, owner_id, name, description, is_private, created_at
		FROM libraries
		WHERE owner_id = $1
		ORDER BY created_at DESC
	`

	err := r.db.SelectContext(ctx, &libraries, query, ownerID)
	if err != nil {
		return nil, err
	}

	return libraries, nil
}

func (r *LibraryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `
		DELETE FROM libraries
		WHERE id = $1
	`

	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
