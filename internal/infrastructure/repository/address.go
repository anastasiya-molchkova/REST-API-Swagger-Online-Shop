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

type AddressRepo struct {
	pool    *pgxpool.Pool
	queries *db.QueryStore
}

func NewAddressRepo(pool *pgxpool.Pool, queries *db.QueryStore) *AddressRepo {
	return &AddressRepo{pool: pool, queries: queries}
}

func (r *AddressRepo) GetByID(ctx context.Context, id uuid.UUID) (model.Address, error) {
	query, err := r.queries.Get("GetAddressByID")
	if err != nil {
		return model.Address{}, err
	}

	var d dao.AddressDAO
	err = r.pool.QueryRow(ctx, query, id).Scan(&d.ID, &d.Country, &d.City, &d.Street)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Address{}, serviceRepo.ErrNotFound
		}
		return model.Address{}, fmt.Errorf("get address by id: %w", err)
	}

	return mapper.AddressToDomain(d), nil
}

func (r *AddressRepo) GetOrCreate(ctx context.Context, country, city, street string) (model.Address, error) {
	findQuery, err := r.queries.Get("FindAddress")
	if err != nil {
		return model.Address{}, err
	}

	var d dao.AddressDAO
	err = r.pool.QueryRow(ctx, findQuery, country, city, street).Scan(&d.ID, &d.Country, &d.City, &d.Street)
	if err == nil {
		return mapper.AddressToDomain(d), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Address{}, fmt.Errorf("find address: %w", err)
	}

	createQuery, err := r.queries.Get("CreateAddress")
	if err != nil {
		return model.Address{}, err
	}

	err = r.pool.QueryRow(ctx, createQuery, country, city, street).Scan(&d.ID, &d.Country, &d.City, &d.Street)
	if err != nil {
		return model.Address{}, fmt.Errorf("create address: %w", err)
	}

	return mapper.AddressToDomain(d), nil
}
