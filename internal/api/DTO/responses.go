package dto

import (
	"time"

	"github.com/google/uuid"
)

type ClientResponse struct {
	ID               uuid.UUID  `json:"id"`
	Name             string     `json:"name"`
	Surname          string     `json:"surname"`
	Birthday         *time.Time `json:"birthday,omitempty"`
	Gender           *string    `json:"gender,omitempty"`
	RegistrationDate time.Time  `json:"registration_date"`
	AddressID        *uuid.UUID `json:"address_id,omitempty"`
}

type ClientsResponse struct {
	Clients []ClientResponse `json:"clients"`
	Total   int              `json:"total"`
}

type ProductResponse struct {
	ID             uuid.UUID  `json:"id"`
	Name           string     `json:"name"`
	CategoryID     *uuid.UUID `json:"category_id,omitempty"`
	Price          float64    `json:"price"`
	AvailableStock int        `json:"available_stock"`
	LastUpdateDate *time.Time `json:"last_update_date,omitempty"`
	SupplierID     *uuid.UUID `json:"supplier_id,omitempty"`
}

type ProductsResponse struct {
	Products []ProductResponse `json:"products"`
}

type ImageResponse struct {
	ID        uuid.UUID `json:"id"`
	ProductID uuid.UUID `json:"product_id"`
}

type ImagesResponse struct {
	Images []ImageResponse `json:"images"`
}

type SupplierResponse struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	AddressID   *uuid.UUID `json:"address_id,omitempty"`
	PhoneNumber string     `json:"phone_number"`
}

type SuppliersResponse struct {
	Suppliers []SupplierResponse `json:"suppliers"`
}
