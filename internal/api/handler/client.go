package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	dto "online/internal/api/DTO"
	"online/internal/api/mapper"
	"online/internal/service"

	"github.com/google/uuid"
)

type ClientHandler struct {
	service *service.ClientService
}

func NewClientHandler(s *service.ClientService) *ClientHandler {
	return &ClientHandler{service: s}
}

// CreateClient godoc
// @Summary      Добавить клиента
// @Description  Создает нового клиента и при необходимости создает новый адрес в БД
// @Tags         clients
// @Accept       json
// @Produce      json
// @Param        input body dto.CreateClientRequest true "Данные нового клиента"
// @Success      201 {object} dto.ClientResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/clients [post]
func (h *ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateClientRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный формат JSON")
		return
	}

	if msg := validateCreateClient(req); msg != "" {
		writeError(w, http.StatusBadRequest, msg)
		return
	}

	created, err := h.service.Create(r.Context(), mapper.CreateClientRequestToService(req))
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, mapper.ClientDetailsToResponse(created))
}

// DeleteClient godoc
// @Summary      Удалить клиента
// @Description  Удаляет клиента по его UUID
// @Tags         clients
// @Produce      json
// @Param        id path string true "UUID клиента" Format(uuid)
// @Success      204 "Клиент успешно удален"
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/clients/{id} [delete]
func (h *ClientHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID клиента")
		return
	}

	if err := h.service.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// GetClientsByNameAndSurname godoc
// @Summary      Поиск клиентов по имени и фамилии
// @Description  Возвращает список клиентов, подходящих под переданные имя и фамилию
// @Tags         clients
// @Produce      json
// @Param        name    query string true  "Имя клиента"
// @Param        surname query string true  "Фамилия клиента"
// @Param        limit   query int    false "Лимит записей"
// @Param        offset  query int    false "Смещение"
// @Success      200 {object} dto.ClientsResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/clients/search [get]
func (h *ClientHandler) GetByNameAndSurname(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	surname := strings.TrimSpace(r.URL.Query().Get("surname"))
	if name == "" || surname == "" {
		writeError(w, http.StatusBadRequest, "параметры name и surname обязательны")
		return
	}

	var limit, offset int
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		val, err := strconv.Atoi(lStr)
		if err != nil || val < 0 {
			writeError(w, http.StatusBadRequest, "некорректный параметр limit")
			return
		}
		limit = val
	}
	if oStr := r.URL.Query().Get("offset"); oStr != "" {
		val, err := strconv.Atoi(oStr)
		if err != nil || val < 0 {
			writeError(w, http.StatusBadRequest, "некорректный параметр offset")
			return
		}
		offset = val
	}

	list, err := h.service.GetByNameAndSurname(r.Context(), name, surname, limit, offset)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, mapper.ClientsListToResponse(list))
}

// GetAllClients godoc
// @Summary      Получить всех клиентов
// @Description  Возвращает всех клиентов с опциональной пагинацией (limit и offset)
// @Tags         clients
// @Produce      json
// @Param        limit  query int false "Лимит записей"
// @Param        offset query int false "Смещение"
// @Success      200 {object} dto.ClientsResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/clients [get]
func (h *ClientHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	var limitPtr, offsetPtr *int

	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		val, err := strconv.Atoi(lStr)
		if err != nil || val < 0 {
			writeError(w, http.StatusBadRequest, "некорректный параметр limit")
			return
		}
		limitPtr = &val
	}
	if oStr := r.URL.Query().Get("offset"); oStr != "" {
		val, err := strconv.Atoi(oStr)
		if err != nil || val < 0 {
			writeError(w, http.StatusBadRequest, "некорректный параметр offset")
			return
		}
		offsetPtr = &val
	}

	list, err := h.service.GetAll(r.Context(), limitPtr, offsetPtr)
	if err != nil {
		handleServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, mapper.ClientsListToResponse(list))
}

// UpdateClientAddress godoc
// @Summary      Изменить адрес клиента
// @Description  Находит или создает новый адрес в БД и привязывает его к клиенту
// @Tags         clients
// @Accept       json
// @Produce      json
// @Param        id    path string                         true "UUID клиента" Format(uuid)
// @Param        input body dto.UpdateClientAddressRequest true "Новый адрес"
// @Success      200 {object} dto.ClientResponse
// @Failure      400 {object} dto.ErrorResponse
// @Failure      404 {object} dto.ErrorResponse
// @Failure      500 {object} dto.ErrorResponse
// @Router       /api/v1/clients/{id}/address [patch]
func (h *ClientHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "некорректный UUID клиента")
		return
	}

	var req dto.UpdateClientAddressRequest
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

	writeJSON(w, http.StatusOK, mapper.ClientDetailsToResponse(updated))
}

func validateCreateClient(req dto.CreateClientRequest) string {
	if strings.TrimSpace(req.ClientName) == "" {
		return "поле client_name обязательно для заполнения"
	}
	if strings.TrimSpace(req.ClientSurname) == "" {
		return "поле client_surname обязательно для заполнения"
	}
	if req.Gender != "" && req.Gender != "male" && req.Gender != "female" && req.Gender != "unknown" {
		return "поле gender должно принимать одно из значений: male, female, unknown"
	}
	return validateAddress(req.Address)
}
