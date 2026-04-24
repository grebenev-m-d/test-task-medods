package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	if err := validateInput(input.Title, input.Status, input.Scheduling); err != nil {
		return nil, err
	}
	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	now := s.now()
	task := &taskdomain.Task{
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		Status:      input.Status,
		Scheduling:  input.Scheduling,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	return s.repo.Create(ctx, task)
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	if err := validateInput(input.Title, input.Status, input.Scheduling); err != nil {
		return nil, err
	}

	task := &taskdomain.Task{
		ID:          id,
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		Status:      input.Status,
		Scheduling:  input.Scheduling,
		UpdatedAt:   s.now(),
	}

	return s.repo.Update(ctx, task)
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func validateInput(title string, status taskdomain.Status, scheduling taskdomain.Scheduling) error {
	if strings.TrimSpace(title) == "" {
		return fmt.Errorf("%w: title is required", ErrInvalidInput)
	}
	if status != "" && !status.Valid() {
		return fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}
	return validateScheduling(scheduling)
}

func validateScheduling(s taskdomain.Scheduling) error {
	if s.Rule == nil {
		return nil
	}
	r := s.Rule
	if len(r.Daily) == 0 && len(r.Weekly) == 0 && len(r.Monthly) == 0 &&
		len(r.Yearly) == 0 && len(r.Dates) == 0 && r.EvenOdd == nil {
		return fmt.Errorf("%w: rule must have at least one schedule", ErrInvalidInput)
	}
	for _, d := range r.Daily {
		if d.EveryDays <= 0 {
			return fmt.Errorf("%w: every_days must be positive", ErrInvalidInput)
		}
	}
	for _, m := range r.Monthly {
		if m.Day < 1 || m.Day > 30 {
			return fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
	}
	now := time.Now().UTC()
	for _, d := range r.Dates {
		if !d.After(now) {
			return fmt.Errorf("%w: dates must be in the future", ErrInvalidInput)
		}
	}
	return nil
}
