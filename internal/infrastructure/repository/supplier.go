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

type SupplierRepo struct {
	pool    *pgxpool.Pool
	queries *db.QueryStore
}

func NewSupplierRepo(pool *pgxpool.Pool, queries *db.QueryStore) *SupplierRepo {
	return &SupplierRepo{pool: pool, queries: queries}
}

func (r *SupplierRepo) Create(ctx context.Context, supplier model.Supplier) (model.Supplier, error) {
	query, err := r.queries.Get("CreateSupplier")
	if err != nil {
		return model.Supplier{}, err
	}

	d := mapper.SupplierToDAO(supplier)
	var created dao.SupplierDAO
	err = r.pool.QueryRow(ctx, query, d.Name, d.AddressID, d.PhoneNumber).Scan(
		&created.ID, &created.Name, &created.AddressID, &created.PhoneNumber,
	)
	if err != nil {
		return model.Supplier{}, fmt.Errorf("create supplier: %w", err)
	}

	return mapper.SupplierToDomain(created), nil
}

func (r *SupplierRepo) UpdateAddress(ctx context.Context, id uuid.UUID, addressID uuid.UUID) error {
	query, err := r.queries.Get("UpdateSupplierAddress")
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, query, addressID, id)
	if err != nil {
		return fmt.Errorf("update supplier address: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return serviceRepo.ErrNotFound
	}
	return nil
}

func (r *SupplierRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, err := r.queries.Get("DeleteSupplier")
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete supplier: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return serviceRepo.ErrNotFound
	}
	return nil
}

func (r *SupplierRepo) GetAll(ctx context.Context) ([]model.Supplier, error) {
	query, err := r.queries.Get("GetAllSuppliers")
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("get all suppliers: %w", err)
	}
	defer rows.Close()

	var result []model.Supplier
	for rows.Next() {
		var d dao.SupplierDAO
		if err := rows.Scan(&d.ID, &d.Name, &d.AddressID, &d.PhoneNumber); err != nil {
			return nil, fmt.Errorf("scan supplier: %w", err)
		}
		result = append(result, mapper.SupplierToDomain(d))
	}
	return result, rows.Err()
}

func (r *SupplierRepo) GetByID(ctx context.Context, id uuid.UUID) (model.Supplier, error) {
	query, err := r.queries.Get("GetSupplierByID")
	if err != nil {
		return model.Supplier{}, err
	}

	var d dao.SupplierDAO
	err = r.pool.QueryRow(ctx, query, id).Scan(&d.ID, &d.Name, &d.AddressID, &d.PhoneNumber)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Supplier{}, serviceRepo.ErrNotFound
		}
		return model.Supplier{}, fmt.Errorf("get supplier by id: %w", err)
	}

	return mapper.SupplierToDomain(d), nil
}
