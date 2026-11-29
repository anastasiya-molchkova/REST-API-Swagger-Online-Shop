package repository

import (
	"context"
	"errors"
	"fmt"

	"online/internal/domain/model"
	"online/internal/infrastructure/db"
	"online/internal/infrastructure/db/dao"
	"online/internal/infrastructure/db/mapper"
	serviceRepo "online/internal/service/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryRepo struct {
	pool    *pgxpool.Pool
	queries *db.QueryStore
}

func NewCategoryRepo(pool *pgxpool.Pool, queries *db.QueryStore) *CategoryRepo {
	return &CategoryRepo{pool: pool, queries: queries}
}

func (r *CategoryRepo) GetByID(ctx context.Context, id uuid.UUID) (model.Category, error) {
	query, err := r.queries.Get("GetCategoryByID")
	if err != nil {
		return model.Category{}, err
	}

	var d dao.CategoryDAO
	err = r.pool.QueryRow(ctx, query, id).Scan(&d.ID, &d.Name)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Category{}, serviceRepo.ErrNotFound
		}
		return model.Category{}, fmt.Errorf("get category by id: %w", err)
	}

	return mapper.CategoryToDomain(d), nil
}
