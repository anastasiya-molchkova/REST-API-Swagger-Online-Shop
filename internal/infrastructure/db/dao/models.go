package dao

import (
	"time"

	"github.com/google/uuid"
)

type ClientDAO struct {
	ID               uuid.UUID  `db:"id"`
	ClientName       string     `db:"client_name"`
	ClientSurname    string     `db:"client_surname"`
	Birthday         *time.Time `db:"birthday"`
	Gender           *string    `db:"gender"`
	RegistrationDate time.Time  `db:"registration_date"`
	AddressID        *uuid.UUID `db:"address_id"`
}

type SupplierDAO struct {
	ID          uuid.UUID  `db:"id"`
	Name        string     `db:"name"`
	AddressID   *uuid.UUID `db:"address_id"`
	PhoneNumber string     `db:"phone_number"`
}

type ProductDAO struct {
	ID             uuid.UUID  `db:"id"`
	Name           string     `db:"name"`
	CategoryID     *uuid.UUID `db:"category_id"`
	Price          float64    `db:"price"`
	AvailableStock int        `db:"available_stock"`
	LastUpdateDate *time.Time `db:"last_update_date"`
	SupplierID     *uuid.UUID `db:"supplier_id"`
}

type ImageDAO struct {
	ID    uuid.UUID `db:"id"`
	Image []byte    `db:"image"`
}

type ProductImagesDAO struct {
	ProductID uuid.UUID `db:"product_id"`
	ImageID   uuid.UUID `db:"image_id"`
}

type AddressDAO struct {
	ID      uuid.UUID `db:"id"`
	Country string    `db:"country"`
	City    string    `db:"city"`
	Street  string    `db:"street"`
}

type CategoryDAO struct {
	ID   uuid.UUID `db:"id"`
	Name string    `db:"name"`
}
