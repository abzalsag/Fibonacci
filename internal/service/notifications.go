package service

import (
	"context"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type NotificationsRepository interface {
	List(context.Context, string, int) ([]postgres.Notification, error)
}

type NotificationsService struct {
	repo NotificationsRepository
}

func NewNotificationsService(repo NotificationsRepository) *NotificationsService {
	return &NotificationsService{repo: repo}
}

func (s *NotificationsService) List(
	ctx context.Context,
	userID string,
	limit int,
) ([]postgres.Notification, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	return s.repo.List(ctx, userID, limit)
}
