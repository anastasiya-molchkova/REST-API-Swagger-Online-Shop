package service

import (
	"context"

	domain "online/internal/domain/model"
	"online/internal/service/mapper"
	serviceModel "online/internal/service/model"
	"online/internal/service/repository"

	"github.com/google/uuid"
)

type SupplierService struct {
	supplierRepo repository.SupplierRepository
	addressRepo  repository.AddressRepository
}

func NewSupplierService(supplierRepo repository.SupplierRepository, addressRepo repository.AddressRepository) *SupplierService {
	return &SupplierService{
		supplierRepo: supplierRepo,
		addressRepo:  addressRepo,
	}
}

func (s *SupplierService) Create(ctx context.Context, in serviceModel.CreateSupplierInput) (serviceModel.SupplierDetails, error) {
	var addressID *uuid.UUID
	var addrPtr *domain.Address

	if in.Address != nil {
		addr, err := s.addressRepo.GetOrCreate(ctx, in.Address.Country, in.Address.City, in.Address.Street)
		if err != nil {
			return serviceModel.SupplierDetails{}, err
		}
		addressID = &addr.ID
		addrPtr = &addr
	}

	supDomain := mapper.SupplierInputToDomain(in, addressID)
	created, err := s.supplierRepo.Create(ctx, supDomain)
	if err != nil {
		return serviceModel.SupplierDetails{}, err
	}

	return mapper.SupplierToDetails(created, addrPtr), nil
}

func (s *SupplierService) UpdateAddress(ctx context.Context, id uuid.UUID, addrIn serviceModel.AddressInput) (serviceModel.SupplierDetails, error) {
	addr, err := s.addressRepo.GetOrCreate(ctx, addrIn.Country, addrIn.City, addrIn.Street)
	if err != nil {
		return serviceModel.SupplierDetails{}, err
	}

	if err := s.supplierRepo.UpdateAddress(ctx, id, addr.ID); err != nil {
		return serviceModel.SupplierDetails{}, err
	}

	updated, err := s.supplierRepo.GetByID(ctx, id)
	if err != nil {
		return serviceModel.SupplierDetails{}, err
	}

	return mapper.SupplierToDetails(updated, &addr), nil
}

func (s *SupplierService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.supplierRepo.Delete(ctx, id)
}

func (s *SupplierService) GetAll(ctx context.Context) (serviceModel.SuppliersList, error) {
	suppliers, err := s.supplierRepo.GetAll(ctx)
	if err != nil {
		return serviceModel.SuppliersList{}, err
	}

	detailsList := make([]serviceModel.SupplierDetails, 0, len(suppliers))
	for _, sup := range suppliers {
		var addrPtr *domain.Address
		if sup.AddressID != nil {
			addr, err := s.addressRepo.GetByID(ctx, *sup.AddressID)
			if err == nil {
				addrPtr = &addr
			}
		}
		detailsList = append(detailsList, mapper.SupplierToDetails(sup, addrPtr))
	}

	return serviceModel.SuppliersList{
		Suppliers: detailsList,
		Total:     len(detailsList),
	}, nil
}

func (s *SupplierService) GetByID(ctx context.Context, id uuid.UUID) (serviceModel.SupplierDetails, error) {
	sup, err := s.supplierRepo.GetByID(ctx, id)
	if err != nil {
		return serviceModel.SupplierDetails{}, err
	}

	var addrPtr *domain.Address
	if sup.AddressID != nil {
		addr, err := s.addressRepo.GetByID(ctx, *sup.AddressID)
		if err == nil {
			addrPtr = &addr
		}
	}

	return mapper.SupplierToDetails(sup, addrPtr), nil
}
