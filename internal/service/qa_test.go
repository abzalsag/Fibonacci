package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/abzalsag/fibonacci/internal/repository/postgres"
)

type qaRepoFake struct {
	userID, productID, questionID, question, answer string
	limit, offset                                   int
	err                                             error
}

func (f *qaRepoFake) CreateQuestion(ctx context.Context, userID, productID, question string) (*postgres.Question, error) {
	f.userID, f.productID, f.question = userID, productID, question
	return nil, f.err
}
func (f *qaRepoFake) CreateAnswer(ctx context.Context, userID, questionID, answer string) (*postgres.Answer, error) {
	f.userID, f.questionID, f.answer = userID, questionID, answer
	return nil, f.err
}
func (f *qaRepoFake) ListByProduct(ctx context.Context, productID string, limit, offset int) ([]postgres.Question, error) {
	f.productID, f.limit, f.offset = productID, limit, offset
	return []postgres.Question{}, f.err
}
func (f *qaRepoFake) DeleteQuestion(ctx context.Context, userID, questionID string) error {
	f.userID, f.questionID = userID, questionID
	return f.err
}

func TestQAServiceQuestionValidation(t *testing.T) {
	tests := []struct {
		name, question string
		wantError      bool
	}{
		{"too short", "ab", true},
		{"valid", "abc", false},
		{"too long", strings.Repeat("a", 2001), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &qaRepoFake{}
			_, err := NewQAService(repo).CreateQuestion(context.Background(), "u1", "p1", tt.question)
			if (err != nil) != tt.wantError {
				t.Fatalf("error = %v, wantError %v", err, tt.wantError)
			}
			if !tt.wantError && repo.question != tt.question {
				t.Fatal("repository did not receive question")
			}
		})
	}
}

func TestQAServiceAnswerValidation(t *testing.T) {
	tests := []struct {
		name, answer string
		wantError    bool
	}{
		{"empty", "", true},
		{"whitespace", "   ", true},
		{"valid", "Answer", false},
		{"too long", strings.Repeat("a", 2001), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &qaRepoFake{}
			_, err := NewQAService(repo).CreateAnswer(context.Background(), "u1", "q1", tt.answer)
			if (err != nil) != tt.wantError {
				t.Fatalf("error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestQAServiceTrimsText(t *testing.T) {
	repo := &qaRepoFake{}
	svc := NewQAService(repo)
	_, err := svc.CreateQuestion(context.Background(), "u1", "p1", "  question  ")
	if err != nil {
		t.Fatal(err)
	}
	if repo.question != "question" {
		t.Fatalf("question = %q", repo.question)
	}
	_, err = svc.CreateAnswer(context.Background(), "u1", "q1", "  answer  ")
	if err != nil {
		t.Fatal(err)
	}
	if repo.answer != "answer" {
		t.Fatalf("answer = %q", repo.answer)
	}
}

func TestQAServiceListPagination(t *testing.T) {
	repo := &qaRepoFake{}
	_, err := NewQAService(repo).ListByProduct(context.Background(), "p1", 150, -2)
	if err != nil {
		t.Fatal(err)
	}
	if repo.limit != 100 || repo.offset != 0 {
		t.Fatalf("limit=%d offset=%d", repo.limit, repo.offset)
	}
}

func TestQAServicePropagatesErrors(t *testing.T) {
	expected := errors.New("database unavailable")
	repo := &qaRepoFake{err: expected}
	svc := NewQAService(repo)

	_, err := svc.CreateQuestion(context.Background(), "u1", "p1", "question")
	if !errors.Is(err, expected) {
		t.Fatalf("CreateQuestion error = %v", err)
	}
	_, err = svc.CreateAnswer(context.Background(), "u1", "q1", "answer")
	if !errors.Is(err, expected) {
		t.Fatalf("CreateAnswer error = %v", err)
	}
	_, err = svc.ListByProduct(context.Background(), "p1", 20, 0)
	if !errors.Is(err, expected) {
		t.Fatalf("ListByProduct error = %v", err)
	}
	if err = svc.DeleteQuestion(context.Background(), "u1", "q1"); !errors.Is(err, expected) {
		t.Fatalf("DeleteQuestion error = %v", err)
	}
}
