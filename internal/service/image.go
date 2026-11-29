package service

import (
	"context"

	domain "online/internal/domain/model"
	"online/internal/service/repository"

	"github.com/google/uuid"
)

type ImageService struct {
	imageRepo   repository.ImageRepository
	productRepo repository.ProductRepository
}

func NewImageService(imageRepo repository.ImageRepository, productRepo repository.ProductRepository) *ImageService {
	return &ImageService{
		imageRepo:   imageRepo,
		productRepo: productRepo,
	}
}

func (s *ImageService) AddToProduct(ctx context.Context, productID uuid.UUID, data []byte) (domain.Image, error) {
	if _, err := s.productRepo.GetByID(ctx, productID); err != nil {
		return domain.Image{}, err
	}

	img, err := s.imageRepo.Create(ctx, data)
	if err != nil {
		return domain.Image{}, err
	}

	err = s.imageRepo.LinkToProduct(ctx, domain.ProductImages{
		ProductID: productID,
		ImageID:   img.ID,
	})
	if err != nil {
		return domain.Image{}, err
	}

	return img, nil
}

func (s *ImageService) Update(ctx context.Context, id uuid.UUID, data []byte) error {
	return s.imageRepo.Update(ctx, id, data)
}

func (s *ImageService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.imageRepo.Delete(ctx, id)
}

func (s *ImageService) GetFirstByProductID(ctx context.Context, productID uuid.UUID) (domain.Image, error) {
	images, err := s.imageRepo.GetByProductID(ctx, productID)
	if err != nil {
		return domain.Image{}, err
	}
	if len(images) == 0 {
		return domain.Image{}, repository.ErrNotFound
	}
	return images[0], nil
}

func (s *ImageService) GetByID(ctx context.Context, id uuid.UUID) (domain.Image, error) {
	return s.imageRepo.GetByID(ctx, id)
}
