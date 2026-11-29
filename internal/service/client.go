package service

import (
	"context"

	domain "online/internal/domain/model"
	"online/internal/service/mapper"
	serviceModel "online/internal/service/model"
	"online/internal/service/repository"

	"github.com/google/uuid"
)

type ClientService struct {
	clientRepo  repository.ClientRepository
	addressRepo repository.AddressRepository
}

func NewClientService(clientRepo repository.ClientRepository, addressRepo repository.AddressRepository) *ClientService {
	return &ClientService{
		clientRepo:  clientRepo,
		addressRepo: addressRepo,
	}
}

func (s *ClientService) Create(ctx context.Context, in serviceModel.CreateClientInput) (serviceModel.ClientDetails, error) {
	var addressID *uuid.UUID
	var addrPtr *domain.Address

	if in.Address != nil {
		addr, err := s.addressRepo.GetOrCreate(ctx, in.Address.Country, in.Address.City, in.Address.Street)
		if err != nil {
			return serviceModel.ClientDetails{}, err
		}
		addressID = &addr.ID
		addrPtr = &addr
	}

	clientDomain := mapper.ClientInputToDomain(in, addressID)
	created, err := s.clientRepo.Create(ctx, clientDomain)
	if err != nil {
		return serviceModel.ClientDetails{}, err
	}

	return mapper.ClientToDetails(created, addrPtr), nil
}

func (s *ClientService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.clientRepo.Delete(ctx, id)
}

func (s *ClientService) GetByNameAndSurname(ctx context.Context, name, surname string, limit, offset int) (serviceModel.ClientsList, error) {
	clients, total, err := s.clientRepo.GetByNameAndSurname(ctx, name, surname, limit, offset)
	if err != nil {
		return serviceModel.ClientsList{}, err
	}

	detailsList, err := s.enrichClients(ctx, clients)
	if err != nil {
		return serviceModel.ClientsList{}, err
	}

	return serviceModel.ClientsList{
		Clients: detailsList,
		Total:   total,
	}, nil
}

func (s *ClientService) GetAll(ctx context.Context, limit, offset *int) (serviceModel.ClientsList, error) {
	clients, total, err := s.clientRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return serviceModel.ClientsList{}, err
	}

	detailsList, err := s.enrichClients(ctx, clients)
	if err != nil {
		return serviceModel.ClientsList{}, err
	}

	return serviceModel.ClientsList{
		Clients: detailsList,
		Total:   total,
	}, nil
}

func (s *ClientService) UpdateAddress(ctx context.Context, id uuid.UUID, addrIn serviceModel.AddressInput) (serviceModel.ClientDetails, error) {
	addr, err := s.addressRepo.GetOrCreate(ctx, addrIn.Country, addrIn.City, addrIn.Street)
	if err != nil {
		return serviceModel.ClientDetails{}, err
	}

	if err := s.clientRepo.UpdateAddress(ctx, id, addr.ID); err != nil {
		return serviceModel.ClientDetails{}, err
	}

	updated, err := s.clientRepo.GetByID(ctx, id)
	if err != nil {
		return serviceModel.ClientDetails{}, err
	}

	return mapper.ClientToDetails(updated, &addr), nil
}

func (s *ClientService) enrichClients(ctx context.Context, clients []domain.Client) ([]serviceModel.ClientDetails, error) {
	result := make([]serviceModel.ClientDetails, 0, len(clients))
	for _, c := range clients {
		var addrPtr *domain.Address
		if c.AddressID != nil {
			addr, err := s.addressRepo.GetByID(ctx, *c.AddressID)
			if err == nil {
				addrPtr = &addr
			}
		}
		result = append(result, mapper.ClientToDetails(c, addrPtr))
	}
	return result, nil
}
