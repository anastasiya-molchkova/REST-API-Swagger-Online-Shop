package repository

import (
	"context"

	"online/internal/domain/model"

	"github.com/google/uuid"
)

type ClientRepository interface {
	Create(ctx context.Context, client model.Client) (model.Client, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Client, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetByNameAndSurname(ctx context.Context, name, surname string, limit, offset int) ([]model.Client, int, error)
	GetAll(ctx context.Context, limit, offset *int) ([]model.Client, int, error)
	UpdateAddress(ctx context.Context, id uuid.UUID, addressID uuid.UUID) error
}

type SupplierRepository interface {
	Create(ctx context.Context, supplier model.Supplier) (model.Supplier, error)
	UpdateAddress(ctx context.Context, id uuid.UUID, addressID uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetAll(ctx context.Context) ([]model.Supplier, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Supplier, error)
}

type ProductRepository interface {
	Create(ctx context.Context, product model.Product) (model.Product, error)
	DecreaseStock(ctx context.Context, id uuid.UUID, amount int) (model.Product, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Product, error)
	GetAllAvailable(ctx context.Context) ([]model.Product, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type ImageRepository interface {
	Create(ctx context.Context, data []byte) (model.Image, error)
	LinkToProduct(ctx context.Context, link model.ProductImages) error
	Update(ctx context.Context, id uuid.UUID, data []byte) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByProductID(ctx context.Context, productID uuid.UUID) ([]model.Image, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Image, error)
}

type AddressRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (model.Address, error)
	GetOrCreate(ctx context.Context, country, city, street string) (model.Address, error)
}

type CategoryRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (model.Category, error)
}
