package mapper

import (
	"strings"

	domain "online/internal/domain/model"
	serviceModel "online/internal/service/model"

	"github.com/google/uuid"
)

func FormatAddress(addr *domain.Address) string {
	if addr == nil {
		return ""
	}
	parts := make([]string, 0, 3)
	// TrimSpace удаляет все ведущие и завершающие пробельные символы
	if s := strings.TrimSpace(addr.Country); s != "" {
		parts = append(parts, s)
	}
	if s := strings.TrimSpace(addr.City); s != "" {
		parts = append(parts, s)
	}
	if s := strings.TrimSpace(addr.Street); s != "" {
		parts = append(parts, s)
	}
	return strings.Join(parts, ", ")
}

func ClientInputToDomain(in serviceModel.CreateClientInput, addressID *uuid.UUID) domain.Client {
	return domain.Client{
		Name:      in.Name,
		Surname:   in.Surname,
		Birthday:  in.Birthday,
		Gender:    in.Gender,
		AddressID: addressID,
	}
}

func ClientToDetails(c domain.Client, addr *domain.Address) serviceModel.ClientDetails {
	return serviceModel.ClientDetails{
		ID:               c.ID,
		Name:             c.Name,
		Surname:          c.Surname,
		Birthday:         c.Birthday,
		Gender:           c.Gender,
		RegistrationDate: c.RegistrationDate,
		Address:          FormatAddress(addr),
	}
}

func SupplierInputToDomain(in serviceModel.CreateSupplierInput, addressID *uuid.UUID) domain.Supplier {
	return domain.Supplier{
		Name:        in.Name,
		AddressID:   addressID,
		PhoneNumber: in.PhoneNumber,
	}
}

func SupplierToDetails(s domain.Supplier, addr *domain.Address) serviceModel.SupplierDetails {
	return serviceModel.SupplierDetails{
		ID:          s.ID,
		Name:        s.Name,
		Address:     FormatAddress(addr),
		PhoneNumber: s.PhoneNumber,
	}
}

func ProductInputToDomain(in serviceModel.CreateProductInput) domain.Product {
	return domain.Product{
		Name:           in.Name,
		CategoryID:     in.CategoryID,
		Price:          in.Price,
		AvailableStock: in.AvailableStock,
		SupplierID:     in.SupplierID,
	}
}

func ProductToDetails(p domain.Product, cat *domain.Category, sup *domain.Supplier) serviceModel.ProductDetails {
	var catName string
	if cat != nil {
		catName = cat.Name
	}

	var supName string
	if sup != nil {
		supName = sup.Name
	}

	return serviceModel.ProductDetails{
		ID:             p.ID,
		Name:           p.Name,
		Category:       catName,
		Price:          p.Price,
		AvailableStock: p.AvailableStock,
		LastUpdateDate: p.LastUpdateDate,
		Supplier:       supName,
	}
}
