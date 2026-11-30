package dto

import (
	"time"

	"github.com/google/uuid"
)

type AddressRequest struct {
	Country string `json:"country" example:"Россия"`
	City    string `json:"city" example:"Пятигорск"`
	Street  string `json:"street" example:"ул. Курортная, д. 1"`
}

type CreateClientRequest struct {
	ClientName    string         `json:"client_name" example:"Иван"`
	ClientSurname string         `json:"client_surname" example:"Иванов"`
	Birthday      time.Time      `json:"birthday,omitempty" example:"1990-05-15T00:00:00Z"`
	Gender        string         `json:"gender,omitempty" example:"male"`
	Address       AddressRequest `json:"address"`
}

type UpdateClientAddressRequest struct {
	Address AddressRequest `json:"address"`
}

type CreateSupplierRequest struct {
	Name        string         `json:"name" example:"ООО Поставщик"`
	Address     AddressRequest `json:"address"`
	PhoneNumber string         `json:"phone_number" example:"+79991234567"`
}

type UpdateSupplierAddressRequest struct {
	Address AddressRequest `json:"address"`
}

type CreateProductRequest struct {
	Name           string    `json:"name" example:"Пылесос Roborock 50"`
	CategoryID     uuid.UUID `json:"category_id,omitempty" example:"6cf9a31a-d67f-4d9a-9872-caf93fd8940c"`
	Price          float64   `json:"price" example:"29999.99"`
	AvailableStock int       `json:"available_stock" example:"50"`
	SupplierID     uuid.UUID `json:"supplier_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
}

type DecreaseProductStockRequest struct {
	Amount int `json:"amount" example:"5"`
}

type AddProductImageRequest struct {
	ProductID uuid.UUID `json:"product_id" example:"550e8400-e29b-41d4-a716-446655440002"`
	Image     []byte    `json:"image" swaggertype:"string" format:"base64" example:"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="`
}

type UpdateImageRequest struct {
	Image []byte `json:"image" swaggertype:"string" format:"base64" example:"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="`
}
