package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	dto "online/internal/api/DTO"
	"online/internal/service/repository"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	// payload - основные данные без служебных заголовков, передаются в теле HTTP-запроса или ответа
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, dto.ErrorResponse{
		Code:    status,
		Message: message,
	})
}

func handleServiceError(w http.ResponseWriter, err error) {
	if errors.Is(err, repository.ErrNotFound) {
		writeError(w, http.StatusNotFound, "запись не найдена")
		return
	}
	if errors.Is(err, repository.ErrInsufficientStock) {
		writeError(w, http.StatusBadRequest, "недостаточно товара на складе")
		return
	}
	writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
}

func validateAddress(addr dto.AddressRequest) string {
	if strings.TrimSpace(addr.Country) == "" {
		return "поле country обязательно для заполнения"
	}
	if strings.TrimSpace(addr.City) == "" {
		return "поле city обязательно для заполнения"
	}
	if strings.TrimSpace(addr.Street) == "" {
		return "поле street обязательно для заполнения"
	}
	return ""
}
