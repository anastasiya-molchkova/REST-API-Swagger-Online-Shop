package dto

import (
	"time"

	"github.com/google/uuid"
)

type CreateClientRequest struct {
	Name      string     `json:"name" validate:"required,max=50"`
	Surname   string     `json:"surname" validate:"max=50"`
	Birthday  *time.Time `json:"birthday,omitempty"`
	Gender    string     `json:"gender,omitempty" validate:"omitempty,oneof=male female"`
	AddressID *uuid.UUID `json:"address_id,omitempty"`
}

// UpdateClientAddressRequest represents a request to update a client's address.
type UpdateClientAddressRequest struct {
	Country string `json:"country" validate:"required,max=60"`
	City    string `json:"city" validate:"required,max=60"`
	Street  string `json:"street" validate:"required"`
}

type CreateProductRequest struct {
	Name           string     `json:"name" validate:"required"`
	CategoryID     *uuid.UUID `json:"category_id,omitempty"`
	Price          float64    `json:"price" validate:"gte=0"`
	AvailableStock int        `json:"available_stock" validate:"gte=0"`
	SupplierID     *uuid.UUID `json:"supplier_id,omitempty"`
}

type DecreaseStockRequest struct {
	Quantity int `json:"quantity" validate:"required,gt=0"`
}

type CreateImageRequest struct {
	ProductID uuid.UUID `json:"product_id" validate:"required"`
}

type UpdateImageRequest struct {
	ImageID uuid.UUID `json:"image_id" validate:"required"`
}

type CreateSupplierRequest struct {
	Name        string     `json:"name" validate:"required"`
	AddressID   *uuid.UUID `json:"address_id,omitempty"`
	PhoneNumber string     `json:"phone_number" validate:"required"`
}

type UpdateSupplierAddressRequest struct {
	Country string `json:"country" validate:"required,max=60"`
	City    string `json:"city" validate:"required,max=60"`
	Street  string `json:"street" validate:"required"`
}
