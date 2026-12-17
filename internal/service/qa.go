package service

import (
	"context"
	"errors"
	"strings"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type QARepository interface {
	CreateQuestion(context.Context, string, string, string) (*postgres.Question, error)
	CreateAnswer(context.Context, string, string, string) (*postgres.Answer, error)
	ListByProduct(context.Context, string, int, int) ([]postgres.Question, error)
	DeleteQuestion(context.Context, string, string) error
}

type QAService struct {
	repo QARepository
}

func NewQAService(repo QARepository) *QAService {
	return &QAService{repo: repo}
}

func (s *QAService) CreateQuestion(ctx context.Context, userID, productID, question string) (*postgres.Question, error) {
	question = strings.TrimSpace(question)
	if len(question) < 3 || len(question) > 2000 {
		return nil, errors.New("question must contain between 3 and 2000 characters")
	}
	return s.repo.CreateQuestion(ctx, userID, productID, question)
}

func (s *QAService) CreateAnswer(ctx context.Context, userID, questionID, answer string) (*postgres.Answer, error) {
	answer = strings.TrimSpace(answer)
	if len(answer) == 0 || len(answer) > 2000 {
		return nil, errors.New("answer must contain between 1 and 2000 characters")
	}
	return s.repo.CreateAnswer(ctx, userID, questionID, answer)
}

func (s *QAService) ListByProduct(ctx context.Context, productID string, limit, offset int) ([]postgres.Question, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.ListByProduct(ctx, productID, limit, offset)
}

func (s *QAService) DeleteQuestion(ctx context.Context, userID, questionID string) error {
	return s.repo.DeleteQuestion(ctx, userID, questionID)
}
