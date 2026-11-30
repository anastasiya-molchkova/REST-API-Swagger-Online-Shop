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

type SupplierHandler struct {
	service *service.SupplierService
}

func NewSupplierHandler(s *service.SupplierService) *SupplierHandler {
	return &SupplierHandler{service: s}
}

// CreateSupplier godoc
// @Summary      Добавить поставщика
// @Description  Создает нового поставщика и привязывает его к адресу
// @Tags         suppliers
// @Accept       json
// @Produce      json
// @Param        input body dto.CreateSupplierRequest true "Данные нового поставщика"
// @Success      201 {object} dto.SupplierResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/suppliers [post]
func (h *SupplierHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateSupplierRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный формат JSON")
		return
	}

	if msg := validateCreateSupplier(req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	created, err := h.service.Create(r.Context(), mapper.CreateSupplierRequestToService(req))
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, mapper.SupplierDetailsToResponse(created))
}

// UpdateSupplierAddress godoc
// @Summary      Изменить адрес поставщика
// @Description  Находит или создает новый адрес в БД и обновляет адрес поставщика
// @Tags         suppliers
// @Accept       json
// @Produce      json
// @Param        id    path string                           true "UUID поставщика" Format(uuid)
// @Param        input body dto.UpdateSupplierAddressRequest true "Новый адрес"
// @Success      200 {object} dto.SupplierResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/suppliers/{id}/address [patch]
func (h *SupplierHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID поставщика")
		return
	}

	var req dto.UpdateSupplierAddressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный формат JSON")
		return
	}

	if msg := validateAddress(req.Address); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	updated, err := h.service.UpdateAddress(r.Context(), id, mapper.AddressRequestToService(req.Address))
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, mapper.SupplierDetailsToResponse(updated))
}

// DeleteSupplier godoc
// @Summary      Удалить поставщика
// @Description  Удаляет поставщика по его UUID
// @Tags         suppliers
// @Produce      json
// @Param        id path string true "UUID поставщика" Format(uuid)
// @Success      204 "Поставщик успешно удален"
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/suppliers/{id} [delete]
func (h *SupplierHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID поставщика")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetAllSuppliers godoc
// @Summary      Получить всех поставщиков
// @Description  Возвращает список всех поставщиков
// @Tags         suppliers
// @Produce      json
// @Success      200 {object} dto.SuppliersResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/suppliers [get]
func (h *SupplierHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.GetAll(r.Context())
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, mapper.SuppliersListToResponse(list))
}

// GetSupplierByID godoc
// @Summary      Получить поставщика по ID
// @Description  Возвращает информацию о поставщике по его UUID
// @Tags         suppliers
// @Produce      json
// @Param        id path string true "UUID поставщика" Format(uuid)
// @Success      200 {object} dto.SupplierResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/suppliers/{id} [get]
func (h *SupplierHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID поставщика")
		return
	}

	sup, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, mapper.SupplierDetailsToResponse(sup))
}

func validateCreateSupplier(req dto.CreateSupplierRequest) string {
	if strings.TrimSpace(req.Name) == "" {
		return "поле name обязательно для заполнения"
	}
	if strings.TrimSpace(req.PhoneNumber) == "" {
		return "поле phone_number обязательно для заполнения"
	}
	return validateAddress(req.Address)
}
