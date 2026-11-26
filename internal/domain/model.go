package model

import (
	"time"

	"github.com/google/uuid"
)

type Gender int

const (
	Unknown Gender = iota
	Male
	Female
)

type Supplier struct {
	ID          uuid.UUID
	Name        string
	AddressID   *uuid.UUID
	PhoneNumber string
}

type Client struct {
	ID               uuid.UUID
	Name             string
	Surname          string
	Birthday         *time.Time
	Gender           Gender
	RegistrationDate time.Time
	AddressID        *uuid.UUID
}

type Product struct {
	ID             uuid.UUID
	Name           string
	CategoryID     *uuid.UUID
	Price          float64
	AvailableStock int
	LastUpdateDate *time.Time
	SupplierID     *uuid.UUID
}

type Address struct {
	ID      uuid.UUID
	Country string
	City    string
	Street  string
}

type Image struct {
	ID      uuid.UUID
	Content []byte
}

// type Category struct {
// 	ID   uuid.UUID
// 	Name string
// }

// type ProductImages struct {
// 	ProductID uuid.UUID
// 	ImageID   uuid.UUID
// }
