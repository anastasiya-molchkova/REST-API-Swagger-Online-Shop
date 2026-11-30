package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	dto "online/internal/api/DTO"
	"online/internal/api/mapper"
	"online/internal/service"

	"github.com/google/uuid"
)

type ImageHandler struct {
	service *service.ImageService
}

func NewImageHandler(s *service.ImageService) *ImageHandler {
	return &ImageHandler{service: s}
}

// AddProductImage godoc
// @Summary      Добавить изображение товара
// @Description  Загружает изображение (массив байт в base64) и привязывает его к товару
// @Tags         images
// @Accept       json
// @Produce      json
// @Param        input body dto.AddProductImageRequest true "ID товара и байты изображения"
// @Success      201 {object} dto.ImageResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/images [post]
func (h *ImageHandler) AddToProduct(w http.ResponseWriter, r *http.Request) {
	var req dto.AddProductImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный формат JSON")
		return
	}

	if req.ProductID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "поле product_id обязательно для заполнения")
		return
	}
	if len(req.Image) == 0 {
		writeError(w, http.StatusBadRequest, "поле image не может быть пустым")
		return
	}

	created, err := h.service.AddToProduct(r.Context(), req.ProductID, req.Image)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, mapper.ImageToResponse(created))
}

// UpdateImage godoc
// @Summary      Изменить изображение
// @Description  Заменяет содержимое существующего изображения по его UUID
// @Tags         images
// @Accept       json
// @Produce      json
// @Param        id    path string                 true "UUID изображения" Format(uuid)
// @Param        input body dto.UpdateImageRequest true "Новые байты изображения"
// @Success      204 "Изображение успешно обновлено"
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/images/{id} [put]
func (h *ImageHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID изображения")
		return
	}

	var req dto.UpdateImageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный формат JSON")
		return
	}

	if len(req.Image) == 0 {
		writeError(w, http.StatusBadRequest, "поле image не может быть пустым")
		return
	}

	if err := h.service.Update(r.Context(), id, req.Image); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// DeleteImage godoc
// @Summary      Удалить изображение
// @Description  Удаляет изображение по его UUID
// @Tags         images
// @Produce      json
// @Param        id path string true "UUID изображения" Format(uuid)
// @Success      204 "Изображение успешно удалено"
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/images/{id} [delete]
func (h *ImageHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID изображения")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetImageByProductID godoc
// @Summary      Скачать изображение товара
// @Description  Возвращает бинарный файл первого изображения товара для автоматической загрузки
// @Tags         images
// @Produce      application/octet-stream
// @Param        id path string true "UUID товара" Format(uuid)
// @Success      200 {file} binary
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/products/{id}/image [get]
func (h *ImageHandler) GetByProductID(w http.ResponseWriter, r *http.Request) {
	productID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID товара")
		return
	}

	img, err := h.service.GetFirstByProductID(r.Context(), productID)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeBinaryFile(w, img.ID, img.Content)
}

// GetImageByID godoc
// @Summary      Скачать изображение по ID
// @Description  Возвращает бинарный файл изображения по его UUID для автоматической загрузки
// @Tags         images
// @Produce      application/octet-stream
// @Param        id path string true "UUID изображения" Format(uuid)
// @Success      200 {file} binary
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/images/{id} [get]
func (h *ImageHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID изображения")
		return
	}

	img, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeBinaryFile(w, img.ID, img.Content)
}

func writeBinaryFile(w http.ResponseWriter, id uuid.UUID, data []byte) {
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"image_%s.bin\"", id.String()))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
