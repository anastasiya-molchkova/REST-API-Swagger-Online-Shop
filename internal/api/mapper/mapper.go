package mapper

import (
	"time"

	dto "online/internal/api/DTO"
	domain "online/internal/domain/model"
	serviceModel "online/internal/service/model"

	"github.com/google/uuid"
)

func AddressRequestToService(req dto.AddressRequest) serviceModel.AddressInput {
	return serviceModel.AddressInput{
		Country: req.Country,
		City:    req.City,
		Street:  req.Street,
	}
}

func ParseGender(g string) domain.Gender {
	switch g {
	case "male":
		return domain.Male
	case "female":
		return domain.Female
	default:
		return domain.Unknown
	}
}

func FormatGender(g domain.Gender) string {
	switch g {
	case domain.Male:
		return "male"
	case domain.Female:
		return "female"
	default:
		return "unknown"
	}
}

func CreateClientRequestToService(req dto.CreateClientRequest) serviceModel.CreateClientInput {
	var addr *serviceModel.AddressInput
	if req.Address.Country != "" || req.Address.City != "" || req.Address.Street != "" {
		a := AddressRequestToService(req.Address)
		addr = &a
	}

	var birthday *time.Time
	if !req.Birthday.IsZero() {
		b := req.Birthday
		birthday = &b
	}

	return serviceModel.CreateClientInput{
		Name:     req.ClientName,
		Surname:  req.ClientSurname,
		Birthday: birthday,
		Gender:   ParseGender(req.Gender),
		Address:  addr,
	}
}

func ClientDetailsToResponse(c serviceModel.ClientDetails) dto.ClientResponse {
	var birthday time.Time
	if c.Birthday != nil {
		birthday = *c.Birthday
	}

	return dto.ClientResponse{
		ID:               c.ID,
		Name:             c.Name,
		Surname:          c.Surname,
		Birthday:         birthday,
		Gender:           FormatGender(c.Gender),
		RegistrationDate: c.RegistrationDate,
		Address:          c.Address,
	}
}

func ClientsListToResponse(list serviceModel.ClientsList) dto.ClientsResponse {
	items := make([]dto.ClientResponse, 0, len(list.Clients))
	for _, c := range list.Clients {
		items = append(items, ClientDetailsToResponse(c))
	}
	return dto.ClientsResponse{
		Clients: items,
		Total:   list.Total,
	}
}

func CreateSupplierRequestToService(req dto.CreateSupplierRequest) serviceModel.CreateSupplierInput {
	var addr *serviceModel.AddressInput
	if req.Address.Country != "" || req.Address.City != "" || req.Address.Street != "" {
		a := AddressRequestToService(req.Address)
		addr = &a
	}

	return serviceModel.CreateSupplierInput{
		Name:        req.Name,
		Address:     addr,
		PhoneNumber: req.PhoneNumber,
	}
}

func SupplierDetailsToResponse(s serviceModel.SupplierDetails) dto.SupplierResponse {
	return dto.SupplierResponse{
		ID:          s.ID,
		Name:        s.Name,
		Address:     s.Address,
		PhoneNumber: s.PhoneNumber,
	}
}

func SuppliersListToResponse(list serviceModel.SuppliersList) dto.SuppliersResponse {
	items := make([]dto.SupplierResponse, 0, len(list.Suppliers))
	for _, s := range list.Suppliers {
		items = append(items, SupplierDetailsToResponse(s))
	}
	return dto.SuppliersResponse{
		Suppliers: items,
	}
}

func CreateProductRequestToService(req dto.CreateProductRequest) serviceModel.CreateProductInput {
	var catID *uuid.UUID
	if req.CategoryID != uuid.Nil {
		id := req.CategoryID
		catID = &id
	}

	var supID *uuid.UUID
	if req.SupplierID != uuid.Nil {
		id := req.SupplierID
		supID = &id
	}

	return serviceModel.CreateProductInput{
		Name:           req.Name,
		CategoryID:     catID,
		Price:          req.Price,
		AvailableStock: req.AvailableStock,
		SupplierID:     supID,
	}
}

func ProductDetailsToResponse(p serviceModel.ProductDetails) dto.ProductResponse {
	var lastUpdate time.Time
	if p.LastUpdateDate != nil {
		lastUpdate = *p.LastUpdateDate
	}

	return dto.ProductResponse{
		ID:             p.ID,
		Name:           p.Name,
		Category:       p.Category,
		Price:          p.Price,
		AvailableStock: p.AvailableStock,
		LastUpdateDate: lastUpdate,
		Supplier:       p.Supplier,
	}
}

func ProductsListToResponse(list serviceModel.ProductsList) dto.ProductsResponse {
	items := make([]dto.ProductResponse, 0, len(list.Products))
	for _, p := range list.Products {
		items = append(items, ProductDetailsToResponse(p))
	}
	return dto.ProductsResponse{
		Products: items,
	}
}

func ImageToResponse(img domain.Image) dto.ImageResponse {
	return dto.ImageResponse{
		ID: img.ID,
	}
}
