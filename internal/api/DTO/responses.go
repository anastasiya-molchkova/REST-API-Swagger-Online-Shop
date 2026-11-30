package dto

import (
	"time"

	"github.com/google/uuid"
)

type AddressResponse struct {
	ID      uuid.UUID `json:"id"`
	Country string    `json:"country"`
	City    string    `json:"city"`
	Street  string    `json:"street"`
}

type ClientResponse struct {
	ID               uuid.UUID `json:"id"`
	Name             string    `json:"name"`
	Surname          string    `json:"surname"`
	Birthday         time.Time `json:"birthday,omitempty"`
	Gender           string    `json:"gender,omitempty"`
	RegistrationDate time.Time `json:"registration_date,omitempty"`
	Address          string    `json:"address,omitempty"`
}

type ClientsResponse struct {
	Clients []ClientResponse `json:"clients"`
	Total   int              `json:"total"`
}

type SupplierResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Address     string    `json:"address,omitempty"`
	PhoneNumber string    `json:"phone_number"`
}

type SuppliersResponse struct {
	Suppliers []SupplierResponse `json:"suppliers"`
}

type ProductResponse struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	Category       string    `json:"category,omitempty"`
	Price          float64   `json:"price"`
	AvailableStock int       `json:"available_stock"`
	LastUpdateDate time.Time `json:"last_update_date,omitempty"`
	Supplier       string    `json:"supplier,omitempty"`
}

type ProductsResponse struct {
	Products []ProductResponse `json:"products"`
}

type ImageResponse struct {
	ID uuid.UUID `json:"id"`
}

type ImagesResponse struct {
	Images []ImageResponse `json:"images"`
}

type ErrorResponse struct {
	Code    int    `json:"code" example:"400"`
	Message string `json:"message" example:"некорректный формат JSON"`
}
