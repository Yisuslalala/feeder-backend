package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"feeder-backend/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
)

type FeederRepository interface {
	Create(ctx context.Context, feeder *models.Feeder) error
}

type feederRepository struct {
	db *sql.DB
}

func NewFeederRepository(db *sql.DB) FeederRepository {
	return &feederRepository{
		db: db,
	}
}

func (r *feederRepository) Create(ctx context.Context, feeder *models.Feeder) error {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO feeders (house_id, mac_address, name, pet_type)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`,
		feeder.HouseID,
		feeder.MacAddress,
		feeder.Name,
		feeder.PetType,
	).Scan(&feeder.ID)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrDuplicate
		}

		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return ErrForeignKeyViolation
		}

		return fmt.Errorf("create feeder: %w", err)
	}

	return nil
}
