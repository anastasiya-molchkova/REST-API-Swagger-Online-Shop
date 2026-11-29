package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool" // тут пакет pgx (для Pool)

	"online/internal/domain/model"
	"online/internal/infrastructure/db"
	"online/internal/infrastructure/db/dao"
	"online/internal/infrastructure/db/mapper"
	serviceRepo "online/internal/service/repository"
)

type ClientRepo struct {
	pool    *pgxpool.Pool
	queries *db.QueryStore
}

func NewClientRepo(pool *pgxpool.Pool, queries *db.QueryStore) *ClientRepo {
	return &ClientRepo{pool: pool, queries: queries}
}

func (r *ClientRepo) Create(ctx context.Context, client model.Client) (model.Client, error) {
	query, err := r.queries.Get("CreateClient")
	if err != nil {
		return model.Client{}, err
	}

	d := mapper.ClientToDAO(client) // dao.ClientDAO
	var created dao.ClientDAO
	err = r.pool.QueryRow(ctx, query,
		d.ClientName, d.ClientSurname, d.Birthday, d.Gender, d.AddressID,
	).Scan(
		&created.ID, &created.ClientName, &created.ClientSurname,
		&created.Birthday, &created.Gender, &created.RegistrationDate, &created.AddressID,
	)
	if err != nil {
		return model.Client{}, fmt.Errorf("create client: %w", err)
	}

	return mapper.ClientToDomain(created), nil
}

func (r *ClientRepo) GetByID(ctx context.Context, id uuid.UUID) (model.Client, error) {
	query, err := r.queries.Get("GetClientByID")
	if err != nil {
		return model.Client{}, err
	}

	var d dao.ClientDAO
	err = r.pool.QueryRow(ctx, query, id).Scan(
		&d.ID, &d.ClientName, &d.ClientSurname,
		&d.Birthday, &d.Gender, &d.RegistrationDate, &d.AddressID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Client{}, serviceRepo.ErrNotFound
		}
		return model.Client{}, fmt.Errorf("get client by id: %w", err)
	}

	return mapper.ClientToDomain(d), nil
}

func (r *ClientRepo) Delete(ctx context.Context, id uuid.UUID) error {
	query, err := r.queries.Get("DeleteClient")
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete client: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return serviceRepo.ErrNotFound
	}
	return nil
}

func (r *ClientRepo) GetByNameAndSurname(ctx context.Context, name, surname string, limit, offset int) ([]model.Client, int, error) {
	countQuery, err := r.queries.Get("CountClientsByName")
	if err != nil {
		return nil, 0, err
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery, name, surname).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count clients by name: %w", err)
	}

	query, err := r.queries.Get("GetClientsByNameAndSurname")
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx, query, name, surname, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get clients by name and surname: %w", err)
	}
	defer rows.Close()

	var result []model.Client
	for rows.Next() {
		var d dao.ClientDAO
		if err := rows.Scan(
			&d.ID, &d.ClientName, &d.ClientSurname,
			&d.Birthday, &d.Gender, &d.RegistrationDate, &d.AddressID,
		); err != nil {
			return nil, 0, fmt.Errorf("scan client: %w", err)
		}
		result = append(result, mapper.ClientToDomain(d))
	}
	return result, total, rows.Err()
}

func (r *ClientRepo) GetAll(ctx context.Context, limit, offset *int) ([]model.Client, int, error) {
	countQuery, err := r.queries.Get("CountClients")
	if err != nil {
		return nil, 0, err
	}

	var total int
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count clients: %w", err)
	}

	query, err := r.queries.Get("GetAllClients")
	if err != nil {
		return nil, 0, err
	}

	var limitArg any = nil
	if limit != nil {
		limitArg = *limit
	}
	var offsetArg any = nil
	if offset != nil {
		offsetArg = *offset
	}

	rows, err := r.pool.Query(ctx, query, limitArg, offsetArg)
	if err != nil {
		return nil, 0, fmt.Errorf("get all clients: %w", err)
	}
	defer rows.Close()

	var result []model.Client
	for rows.Next() {
		var d dao.ClientDAO
		if err := rows.Scan(
			&d.ID, &d.ClientName, &d.ClientSurname,
			&d.Birthday, &d.Gender, &d.RegistrationDate, &d.AddressID,
		); err != nil {
			return nil, 0, fmt.Errorf("scan client: %w", err)
		}
		result = append(result, mapper.ClientToDomain(d))
	}
	return result, total, rows.Err()
}

func (r *ClientRepo) UpdateAddress(ctx context.Context, id uuid.UUID, addressID uuid.UUID) error {
	query, err := r.queries.Get("UpdateClientAddress")
	if err != nil {
		return err
	}

	tag, err := r.pool.Exec(ctx, query, addressID, id)
	if err != nil {
		return fmt.Errorf("update client address: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return serviceRepo.ErrNotFound
	}
	return nil
}
