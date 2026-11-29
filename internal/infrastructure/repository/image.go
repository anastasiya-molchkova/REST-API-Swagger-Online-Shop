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

type ImageRepo struct {
	pool    *pgxpool.Pool
	queries *db.QueryStore
}

func NewImageRepo(pool *pgxpool.Pool, queries *db.QueryStore) *ImageRepo {
	return &ImageRepo{pool: pool, queries: queries}
}

func (r *ImageRepo) Create(ctx context.Context, data []byte) (model.Image, error) {
	query, err := r.queries.Get("CreateImage")
	if err != nil {
		return model.Image{}, err
	}

	var d dao.ImageDAO
	err = r.pool.QueryRow(ctx, query, data).Scan(&d.ID, &d.Image)
	if err != nil {
		return model.Image{}, fmt.Errorf("create image: %w", err)
	}

	return mapper.ImageToDomain(d), nil
}

func (r *ImageRepo) LinkToProduct(ctx context.Context, link model.ProductImages) error {
	query, err := r.queries.Get("LinkImageToProduct")
	if err != nil {
		return err
	}

	d := mapper.ProductImagesToDAO(link)
	_, err = r.pool.Exec(ctx, query, d.ProductID, d.ImageID)
	if err != nil {
		return fmt.Errorf("link image to product: %w", err)
	}
	return nil
}

func (r *ImageRepo) Update(ctx context.Context, id uuid.UUID, data []byte) error {
	query, err := r.queries.Get("UpdateImage")
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, query, data, id)
	if err != nil {
		return fmt.Errorf("update image: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return serviceRepo.ErrNotFound
	}
	return nil
}

func (r *ImageRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, err := r.queries.Get("DeleteImage")
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete image: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return serviceRepo.ErrNotFound
	}
	return nil
}

func (r *ImageRepo) GetByProductID(ctx context.Context, productID uuid.UUID) ([]model.Image, error) {
	query, err := r.queries.Get("GetImagesByProductID")
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query, productID)
	if err != nil {
		return nil, fmt.Errorf("get images by product id: %w", err)
	}
	defer rows.Close()

	var result []model.Image
	for rows.Next() {
		var d dao.ImageDAO
		if err := rows.Scan(&d.ID, &d.Image); err != nil {
			return nil, fmt.Errorf("scan image: %w", err)
		}
		result = append(result, mapper.ImageToDomain(d))
	}
	return result, rows.Err()
}

func (r *ImageRepo) GetByID(ctx context.Context, id uuid.UUID) (model.Image, error) {
	query, err := r.queries.Get("GetImageByID")
	if err != nil {
		return model.Image{}, err
	}

	var d dao.ImageDAO
	err = r.pool.QueryRow(ctx, query, id).Scan(&d.ID, &d.Image)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Image{}, serviceRepo.ErrNotFound
		}
		return model.Image{}, fmt.Errorf("get image by id: %w", err)
	}

	return mapper.ImageToDomain(d), nil
}
