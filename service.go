package main

import "errors"

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Calculate(plan string, months int) (int, error) {
	if months <= 0 {
		return 0, errors.New("months must be greater than zero")
	}

	pricePerMonth, err := s.repo.GetPrice(plan)
	if err != nil {
		return 0, err
	}

	return pricePerMonth * months, nil
}
