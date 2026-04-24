package worker

import (
	"context"
	"log/slog"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type Worker struct {
	repo   taskusecase.Repository
	logger *slog.Logger
}

func New(repo taskusecase.Repository, logger *slog.Logger) *Worker {
	return &Worker{repo: repo, logger: logger}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.process(ctx)
		}
	}
}

func (w *Worker) process(ctx context.Context) {
	tasks, err := w.repo.DueNow(ctx)
	if err != nil {
		w.logger.Error("worker: due now", "error", err)
		return
	}
	for _, t := range tasks {
		w.handleTask(ctx, t)
	}
}

func (w *Worker) handleTask(ctx context.Context, t taskdomain.Task) {
	if t.NextRunAt == nil {
		return
	}

	// используем запланированное время из БД, чтобы не зависеть от задержек воркера
	scheduledAt := *t.NextRunAt

	var deadlineAt *time.Time
	if t.Scheduling.Duration != nil {
		// дедлайн occurrence = время запуска + длительность выполнения
		d := scheduledAt.Add(time.Duration(*t.Scheduling.Duration) * time.Minute)
		deadlineAt = &d
	}

	// вычисляем следующий запуск до ProcessOccurrence
	next := t.ComputeNext(scheduledAt)

	if err := w.repo.ProcessOccurrence(ctx, t.ID, scheduledAt, deadlineAt, next); err != nil {
		w.logger.Error("worker: process occurrence", "task_id", t.ID, "error", err)
	}
}
