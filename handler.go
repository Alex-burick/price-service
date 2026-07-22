package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Response struct {
	Plan   string `json:"plan"`
	Months int    `json:"months"`
	Price  int    `json:"price"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetPriceHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	plan := r.URL.Query().Get("plan")
	monthsStr := r.URL.Query().Get("months")

	months, err := strconv.Atoi(monthsStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "months must be a valid number"})
		return
	}

	totalPrice, err := h.service.Calculate(plan, months)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(ErrorResponse{Error: err.Error()})
		return
	}

	resp := Response{
		Plan:   plan,
		Months: months,
		Price:  totalPrice,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
