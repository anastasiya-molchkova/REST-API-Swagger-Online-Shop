package mapper

import (
	"online/internal/domain/model"
	"online/internal/infrastructure/db/dao"
)

func ClientToDomain(d dao.ClientDAO) model.Client {
	gender := model.Unknown
	if d.Gender != nil {
		switch *d.Gender {
		case "male":
			gender = model.Male
		case "female":
			gender = model.Female
		}
	}

	return model.Client{
		ID:               d.ID,
		Name:             d.ClientName,
		Surname:          d.ClientSurname,
		Birthday:         d.Birthday,
		Gender:           gender,
		RegistrationDate: d.RegistrationDate,
		AddressID:        d.AddressID,
	}
}

func ClientToDAO(m model.Client) dao.ClientDAO {
	var genderPtr *string
	switch m.Gender {
	case model.Male:
		g := "male"
		genderPtr = &g
	case model.Female:
		g := "female"
		genderPtr = &g
	}

	return dao.ClientDAO{
		ID:               m.ID,
		ClientName:       m.Name,
		ClientSurname:    m.Surname,
		Birthday:         m.Birthday,
		Gender:           genderPtr,
		RegistrationDate: m.RegistrationDate,
		AddressID:        m.AddressID,
	}
}

func SupplierToDomain(d dao.SupplierDAO) model.Supplier {
	return model.Supplier{
		ID:          d.ID,
		Name:        d.Name,
		AddressID:   d.AddressID,
		PhoneNumber: d.PhoneNumber,
	}
}

func SupplierToDAO(m model.Supplier) dao.SupplierDAO {
	return dao.SupplierDAO{
		ID:          m.ID,
		Name:        m.Name,
		AddressID:   m.AddressID,
		PhoneNumber: m.PhoneNumber,
	}
}

func ProductToDomain(d dao.ProductDAO) model.Product {
	return model.Product{
		ID:             d.ID,
		Name:           d.Name,
		CategoryID:     d.CategoryID,
		Price:          d.Price,
		AvailableStock: d.AvailableStock,
		LastUpdateDate: d.LastUpdateDate,
		SupplierID:     d.SupplierID,
	}
}

func ProductToDAO(m model.Product) dao.ProductDAO {
	return dao.ProductDAO{
		ID:             m.ID,
		Name:           m.Name,
		CategoryID:     m.CategoryID,
		Price:          m.Price,
		AvailableStock: m.AvailableStock,
		LastUpdateDate: m.LastUpdateDate,
		SupplierID:     m.SupplierID,
	}
}

func ImageToDomain(d dao.ImageDAO) model.Image {
	return model.Image{
		ID:      d.ID,
		Content: d.Image,
	}
}

func ProductImagesToDomain(d dao.ProductImagesDAO) model.ProductImages {
	return model.ProductImages{
		ProductID: d.ProductID,
		ImageID:   d.ImageID,
	}
}

func ProductImagesToDAO(m model.ProductImages) dao.ProductImagesDAO {
	return dao.ProductImagesDAO{
		ProductID: m.ProductID,
		ImageID:   m.ImageID,
	}
}

func AddressToDomain(d dao.AddressDAO) model.Address {
	return model.Address{
		ID:      d.ID,
		Country: d.Country,
		City:    d.City,
		Street:  d.Street,
	}
}

func CategoryToDomain(d dao.CategoryDAO) model.Category {
	return model.Category{
		ID:   d.ID,
		Name: d.Name,
	}
}
