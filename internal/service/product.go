package service

import (
	"context"

	domain "online/internal/domain/model"
	"online/internal/service/mapper"
	serviceModel "online/internal/service/model"
	"online/internal/service/repository"

	"github.com/google/uuid"
)

type ProductService struct {
	productRepo  repository.ProductRepository
	categoryRepo repository.CategoryRepository
	supplierRepo repository.SupplierRepository
}

func NewProductService(
	productRepo repository.ProductRepository,
	categoryRepo repository.CategoryRepository,
	supplierRepo repository.SupplierRepository,
) *ProductService {
	return &ProductService{
		productRepo:  productRepo,
		categoryRepo: categoryRepo,
		supplierRepo: supplierRepo,
	}
}

func (s *ProductService) Create(ctx context.Context, in serviceModel.CreateProductInput) (serviceModel.ProductDetails, error) {
	prodDomain := mapper.ProductInputToDomain(in)
	created, err := s.productRepo.Create(ctx, prodDomain)
	if err != nil {
		return serviceModel.ProductDetails{}, err
	}

	return s.enrichProduct(ctx, created), nil
}

func (s *ProductService) DecreaseStock(ctx context.Context, id uuid.UUID, amount int) (serviceModel.ProductDetails, error) {
	updated, err := s.productRepo.DecreaseStock(ctx, id, amount)
	if err != nil {
		return serviceModel.ProductDetails{}, err
	}

	return s.enrichProduct(ctx, updated), nil
}

func (s *ProductService) GetByID(ctx context.Context, id uuid.UUID) (serviceModel.ProductDetails, error) {
	prod, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return serviceModel.ProductDetails{}, err
	}

	return s.enrichProduct(ctx, prod), nil
}

func (s *ProductService) GetAllAvailable(ctx context.Context) (serviceModel.ProductsList, error) {
	products, err := s.productRepo.GetAllAvailable(ctx)
	if err != nil {
		return serviceModel.ProductsList{}, err
	}

	detailsList := make([]serviceModel.ProductDetails, 0, len(products))
	for _, p := range products {
		detailsList = append(detailsList, s.enrichProduct(ctx, p))
	}

	return serviceModel.ProductsList{
		Products: detailsList,
		Total:    len(detailsList),
	}, nil
}

func (s *ProductService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.productRepo.Delete(ctx, id)
}

func (s *ProductService) enrichProduct(ctx context.Context, p domain.Product) serviceModel.ProductDetails {
	var catPtr *domain.Category
	if p.CategoryID != nil {
		if cat, err := s.categoryRepo.GetByID(ctx, *p.CategoryID); err == nil {
			catPtr = &cat
		}
	}

	var supPtr *domain.Supplier
	if p.SupplierID != nil {
		if sup, err := s.supplierRepo.GetByID(ctx, *p.SupplierID); err == nil {
			supPtr = &sup
		}
	}

	return mapper.ProductToDetails(p, catPtr, supPtr)
}
