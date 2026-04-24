package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	sr := schedulingRow(task, task.CreatedAt)
	const q = `
		INSERT INTO tasks (title, description, status,
			scheduling_rule, scheduling_run_at, scheduling_deadline_at, scheduling_duration,
			next_run_at, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, title, description, status,
			scheduling_rule, scheduling_run_at, scheduling_deadline_at, scheduling_duration,
			next_run_at, created_at, updated_at
	`
	row := r.pool.QueryRow(ctx, q,
		task.Title, task.Description, task.Status,
		sr.rule, sr.runAt, sr.deadlineAt, sr.duration, sr.nextRunAt,
		task.CreatedAt, task.UpdatedAt,
	)
	return scanTask(row)
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const q = `
		SELECT id, title, description, status,
			scheduling_rule, scheduling_run_at, scheduling_deadline_at, scheduling_duration,
			next_run_at, created_at, updated_at
		FROM tasks WHERE id = $1
	`
	t, err := scanTask(r.pool.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, taskdomain.ErrNotFound
	}
	return t, err
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	sr := schedulingRow(task, task.UpdatedAt)
	const q = `
		UPDATE tasks SET
			title=$1, description=$2, status=$3,
			scheduling_rule=$4, scheduling_run_at=$5, scheduling_deadline_at=$6, scheduling_duration=$7,
			next_run_at=$8, updated_at=$9
		WHERE id=$10
		RETURNING id, title, description, status,
			scheduling_rule, scheduling_run_at, scheduling_deadline_at, scheduling_duration,
			next_run_at, created_at, updated_at
	`
	t, err := scanTask(r.pool.QueryRow(ctx, q,
		task.Title, task.Description, task.Status,
		sr.rule, sr.runAt, sr.deadlineAt, sr.duration, sr.nextRunAt,
		task.UpdatedAt, task.ID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, taskdomain.ErrNotFound
	}
	return t, err
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM tasks WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}
	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const q = `
		SELECT id, title, description, status,
			scheduling_rule, scheduling_run_at, scheduling_deadline_at, scheduling_duration,
			next_run_at, created_at, updated_at
		FROM tasks ORDER BY id DESC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []taskdomain.Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *t)
	}
	return tasks, rows.Err()
}

// ProcessOccurrence атомарно пишет выполнение и обновляет next_run_at (защита от гонок).
func (r *Repository) ProcessOccurrence(ctx context.Context, taskID int64, scheduledAt time.Time, deadlineAt *time.Time, next time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// FOR UPDATE блокирует задачу до завершения транзакции первого воркера.
	var id int64
	if err := tx.QueryRow(ctx,
		`SELECT id FROM tasks WHERE id=$1 FOR UPDATE`,
		taskID,
	).Scan(&id); err != nil {
		return err
	}

	// ON CONFLICT DO NOTHING защищает от дублей (unique task_id + scheduled_at).
	tag, err := tx.Exec(ctx,
		`INSERT INTO task_occurrences (task_id, scheduled_at, deadline_at)
		 VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`,
		taskID, scheduledAt, deadlineAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		// occurrence уже создан первым воркером,
		// next_run_at тоже уже обновлён
		return tx.Commit(ctx)
	}

	var nextRunAt *time.Time
	if !next.IsZero() {
		nextRunAt = &next
	}
	if _, err = tx.Exec(ctx,
		`UPDATE tasks SET next_run_at=$1 WHERE id=$2`,
		nextRunAt, taskID,
	); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

// DueNow возвращает задачи, готовые к выполнению.
// SKIP LOCKED позволяет нескольким воркерам работать параллельно.
func (r *Repository) DueNow(ctx context.Context) ([]taskdomain.Task, error) {
	const q = `
		SELECT id, title, description, status,
			scheduling_rule, scheduling_run_at, scheduling_deadline_at, scheduling_duration,
			next_run_at, created_at, updated_at
		FROM tasks WHERE next_run_at <= NOW()
		FOR UPDATE SKIP LOCKED
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []taskdomain.Task
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, *t)
	}
	return tasks, rows.Err()
}

// helpers

type rowData struct {
	rule       []byte
	runAt      *time.Time
	deadlineAt *time.Time
	duration   *int
	nextRunAt  *time.Time
}

func schedulingRow(task *taskdomain.Task, now time.Time) rowData {
	s := task.Scheduling
	rd := rowData{
		runAt:      s.RunAt,
		deadlineAt: s.DeadlineAt,
		duration:   s.Duration,
	}
	if s.Rule != nil {
		rd.rule, _ = json.Marshal(s.Rule)
		next := task.ComputeNext(now)
		if !next.IsZero() {
			rd.nextRunAt = &next
		}
	}
	return rd
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task       taskdomain.Task
		ruleRaw    []byte
		runAt      *time.Time
		deadlineAt *time.Time
		duration   *int
		nextRunAt  *time.Time
	)

	if err := scanner.Scan(
		&task.ID, &task.Title, &task.Description, &task.Status,
		&ruleRaw, &runAt, &deadlineAt, &duration,
		&nextRunAt,
		&task.CreatedAt, &task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.NextRunAt = nextRunAt
	task.Scheduling = taskdomain.Scheduling{
		RunAt:      runAt,
		DeadlineAt: deadlineAt,
		Duration:   duration,
	}

	if ruleRaw != nil {
		var rule taskdomain.Rule
		if err := json.Unmarshal(ruleRaw, &rule); err != nil {
			return nil, err
		}
		task.Scheduling.Rule = &rule
	}

	return &task, nil
}
