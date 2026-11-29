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

type ProductRepo struct {
	pool    *pgxpool.Pool
	queries *db.QueryStore
}

func NewProductRepo(pool *pgxpool.Pool, queries *db.QueryStore) *ProductRepo {
	return &ProductRepo{pool: pool, queries: queries}
}

func (r *ProductRepo) Create(ctx context.Context, product model.Product) (model.Product, error) {
	query, err := r.queries.Get("CreateProduct")
	if err != nil {
		return model.Product{}, err
	}

	d := mapper.ProductToDAO(product)
	var created dao.ProductDAO
	err = r.pool.QueryRow(ctx, query,
		d.Name, d.CategoryID, d.Price, d.AvailableStock, d.SupplierID,
	).Scan(
		&created.ID, &created.Name, &created.CategoryID, &created.Price,
		&created.AvailableStock, &created.LastUpdateDate, &created.SupplierID,
	)
	if err != nil {
		return model.Product{}, fmt.Errorf("create product: %w", err)
	}

	return mapper.ProductToDomain(created), nil
}

func (r *ProductRepo) DecreaseStock(ctx context.Context, id uuid.UUID, amount int) (model.Product, error) {
	if _, err := r.GetByID(ctx, id); err != nil {
		return model.Product{}, err
	}

	query, err := r.queries.Get("DecreaseProductStock")
	if err != nil {
		return model.Product{}, err
	}

	var updatedID uuid.UUID
	err = r.pool.QueryRow(ctx, query, amount, id).Scan(&updatedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Product{}, serviceRepo.ErrInsufficientStock
		}
		return model.Product{}, fmt.Errorf("decrease product stock: %w", err)
	}

	return r.GetByID(ctx, updatedID)
}

func (r *ProductRepo) GetByID(ctx context.Context, id uuid.UUID) (model.Product, error) {
	query, err := r.queries.Get("GetProductByID")
	if err != nil {
		return model.Product{}, err
	}

	var d dao.ProductDAO
	err = r.pool.QueryRow(ctx, query, id).Scan(
		&d.ID, &d.Name, &d.CategoryID, &d.Price,
		&d.AvailableStock, &d.LastUpdateDate, &d.SupplierID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Product{}, serviceRepo.ErrNotFound
		}
		return model.Product{}, fmt.Errorf("get product by id: %w", err)
	}

	return mapper.ProductToDomain(d), nil
}

func (r *ProductRepo) GetAllAvailable(ctx context.Context) ([]model.Product, error) {
	query, err := r.queries.Get("GetAllProducts")
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get all available products: %w", err)
	}
	defer rows.Close()

	var result []model.Product
	for rows.Next() {
		var d dao.ProductDAO
		if err := rows.Scan(
			&d.ID, &d.Name, &d.CategoryID, &d.Price,
			&d.AvailableStock, &d.LastUpdateDate, &d.SupplierID,
		); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}

		result = append(result, mapper.ProductToDomain(d))
	}
	return result, rows.Err()
}

func (r *ProductRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, err := r.queries.Get("DeleteProduct")
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return serviceRepo.ErrNotFound
	}
	return nil
}
