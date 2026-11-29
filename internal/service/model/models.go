package model

import (
	"time"

	domain "online/internal/domain/model"

	"github.com/google/uuid"
)

type AddressInput struct {
	Country string
	City    string
	Street  string
}

type CreateClientInput struct {
	Name     string
	Surname  string
	Birthday *time.Time
	Gender   domain.Gender
	Address  *AddressInput
}

type ClientDetails struct {
	ID               uuid.UUID
	Name             string
	Surname          string
	Birthday         *time.Time
	Gender           domain.Gender
	RegistrationDate time.Time
	Address          string
}

type ClientsList struct {
	Clients []ClientDetails
	Total   int
}

type CreateSupplierInput struct {
	Name        string
	Address     *AddressInput
	PhoneNumber string
}

type SupplierDetails struct {
	ID          uuid.UUID
	Name        string
	Address     string
	PhoneNumber string
}

type SuppliersList struct {
	Suppliers []SupplierDetails
	Total     int
}

type CreateProductInput struct {
	Name           string
	CategoryID     *uuid.UUID
	Price          float64
	AvailableStock int
	SupplierID     *uuid.UUID
}

type ProductDetails struct {
	ID             uuid.UUID
	Name           string
	Category       string
	Price          float64
	AvailableStock int
	LastUpdateDate *time.Time
	Supplier       string
}

type ProductsList struct {
	Products []ProductDetails
	Total    int
}
