package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type AdminRepository interface {
	Dashboard(context.Context) (*postgres.AdminDashboard, error)
}

type AdminService struct {
	repo AdminRepository
}

func NewAdminService(repo AdminRepository) *AdminService {
	return &AdminService{repo: repo}
}

func (s *AdminService) Dashboard(ctx context.Context) (*postgres.AdminDashboard, error) {
	return s.repo.Dashboard(ctx)
}
