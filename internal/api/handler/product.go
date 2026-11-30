package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	dto "online/internal/api/DTO"
	"online/internal/api/mapper"
	"online/internal/service"

	"github.com/google/uuid"
)

type ProductHandler struct {
	service *service.ProductService
}

func NewProductHandler(s *service.ProductService) *ProductHandler {
	return &ProductHandler{service: s}
}

// CreateProduct godoc
// @Summary      Добавить товар
// @Description  Создает новый товар в каталоге
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        input body dto.CreateProductRequest true "Данные нового товара"
// @Success      201 {object} dto.ProductResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/products [post]
func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный формат JSON")
		return
	}

	if msg := validateCreateProduct(req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	created, err := h.service.Create(r.Context(), mapper.CreateProductRequestToService(req))
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, mapper.ProductDetailsToResponse(created))
}

// DecreaseProductStock godoc
// @Summary      Уменьшить количество товара
// @Description  Уменьшает доступный остаток товара на складе на указанное количество
// @Tags         products
// @Accept       json
// @Produce      json
// @Param        id    path string                          true "UUID товара" Format(uuid)
// @Param        input body dto.DecreaseProductStockRequest true "Количество для списания"
// @Success      200 {object} dto.ProductResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/products/{id}/stock [patch]
func (h *ProductHandler) DecreaseStock(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID товара")
		return
	}

	var req dto.DecreaseProductStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный формат JSON")
		return
	}

	if req.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "поле amount должно быть больше 0")
		return
	}

	updated, err := h.service.DecreaseStock(r.Context(), id, req.Amount)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, mapper.ProductDetailsToResponse(updated))
}

// GetProductByID godoc
// @Summary      Получить товар по ID
// @Description  Возвращает подробную информацию о товаре по его UUID
// @Tags         products
// @Produce      json
// @Param        id path string true "UUID товара" Format(uuid)
// @Success      200 {object} dto.ProductResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/products/{id} [get]
func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID товара")
		return
	}

	prod, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, mapper.ProductDetailsToResponse(prod))
}

// GetAllAvailableProducts godoc
// @Summary      Получить все доступные товары
// @Description  Возвращает список всех товаров, у которых остаток больше нуля
// @Tags         products
// @Produce      json
// @Success      200 {object} dto.ProductsResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/products [get]
func (h *ProductHandler) GetAllAvailable(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.GetAllAvailable(r.Context())
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, mapper.ProductsListToResponse(list))
}

// DeleteProduct godoc
// @Summary      Удалить товар
// @Description  Удаляет товар по его UUID
// @Tags         products
// @Produce      json
// @Param        id path string true "UUID товара" Format(uuid)
// @Success      204 "Товар успешно удален"
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/products/{id} [delete]
func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID товара")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func validateCreateProduct(req dto.CreateProductRequest) string {
	if strings.TrimSpace(req.Name) == "" {
		return "поле name обязательно для заполнения"
	}
	if req.Price <= 0 {
		return "поле price должно быть больше 0"
	}
	if req.AvailableStock < 0 {
		return "поле available_stock не может быть отрицательным"
	}
	return ""
}
