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

func (r *LibraryRepository) GetTxContext(ctx context.Context) (func(), func() error, context.Context, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, nil, nil, err
	}

	rollback := func() {
		_ = tx.Rollback()
	}

	commit := func() error {
		return tx.Commit()
	}

	txCtx := withTx(ctx, tx)

	return rollback, commit, txCtx, nil
}

func (r *LibraryRepository) Create(ctx context.Context, library *entities.Library) error {
	const query = `
		INSERT INTO libraries (id, owner_id, name, description, is_private, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	if tx, ok := txFromContext(ctx); ok {
		_, err := tx.ExecContext(
			ctx,
			query,
			library.ID,
			library.OwnerID,
			library.Name,
			library.Description,
			library.IsPrivate,
			library.CreatedAt,
		)
		return err
	}

	_, err := r.db.ExecContext(
		ctx,
		query,
		library.ID,
		library.OwnerID,
		library.Name,
		library.Description,
		library.IsPrivate,
		library.CreatedAt,
	)

	return err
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
