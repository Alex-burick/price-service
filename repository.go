package main

import "errors"

type Repository struct {
	prices map[string]int
}

func NewRepository() *Repository {
	return &Repository{
		prices: map[string]int{
			"basic": 2990,
			"pro":   5490,
		},
	}
}

func (r *Repository) GetPrice(plan string) (int, error) {
	price, exists := r.prices[plan]
	if !exists {
		return 0, errors.New("tariff plan not found")
	}
	return price, nil
}
