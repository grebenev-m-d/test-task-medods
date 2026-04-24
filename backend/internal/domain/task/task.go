package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      Status `json:"status"`

	Scheduling Scheduling `json:"scheduling"`
	NextRunAt  *time.Time `json:"next_run_at,omitempty"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Scheduling struct {
	// периодическая задача - nil если разовая
	Rule *Rule `json:"rule,omitempty"`

	// разовая задача
	RunAt      *time.Time `json:"run_at,omitempty"`
	DeadlineAt *time.Time `json:"deadline_at,omitempty"`

	// периодическая задача: длительность одного выполнения в минутах
	Duration *int `json:"duration,omitempty"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

type Rule struct {
	Daily   []DailyRule
	Weekly  []WeeklyRule
	Monthly []MonthlyRule
	Yearly  []YearlyRule
	Dates   []time.Time
	EvenOdd *EvenOddRule
}

// RuleDaily: каждый N день
type DailyRule struct {
	EveryDays int
	Times     []time.Duration
}

// RuleWeekly: дни недели (Пн, Вт и т.д.)
type WeeklyRule struct {
	Weekday time.Weekday
	Times   []time.Duration
}

// RuleMonthly: конкретный день месяца (1-31)
type MonthlyRule struct {
	Day   int
	Times []time.Duration
}

// RuleYearly: конкретные даты выполнения задачи
type YearlyRule struct {
	Month time.Month
	Day   int
	Times []time.Duration
}

// RuleEvenOddDays: чётные дни месяца (true), нечётные (false)
type EvenOddRule struct {
	IsEven bool
	Times  []time.Duration
}

func (t *Task) ComputeNext(from time.Time) time.Time {
	if t.Scheduling.Rule == nil {
		return time.Time{}
	}

	var candidates []time.Time

	for _, r := range t.Scheduling.Rule.Daily {
		next := from.AddDate(0, 0, r.EveryDays)
		for _, dur := range r.Times {
			candidates = append(candidates, midnight(next).Add(dur))
		}
	}

	for _, r := range t.Scheduling.Rule.Weekly {
		daysUntil := (int(r.Weekday) - int(from.Weekday()) + 7) % 7
		if daysUntil == 0 {
			daysUntil = 7 // если сегодня тот же день - берём следующую неделю
		}
		day := from.AddDate(0, 0, daysUntil)
		for _, dur := range r.Times {
			candidates = append(candidates, midnight(day).Add(dur))
		}
	}

	for _, r := range t.Scheduling.Rule.Monthly {
		day := r.Day
		// ограничиваем день последним днём месяца
		lastDay := time.Date(from.Year(), from.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if day > lastDay {
			day = lastDay
		}
		next := time.Date(from.Year(), from.Month(), day, 0, 0, 0, 0, time.UTC)
		if !next.After(from) {
			next = next.AddDate(0, 1, 0)
		}
		for _, dur := range r.Times {
			candidates = append(candidates, next.Add(dur))
		}
	}

	for _, r := range t.Scheduling.Rule.Yearly {
		next := time.Date(from.Year(), r.Month, r.Day, 0, 0, 0, 0, time.UTC)
		// если нормализация сдвинула дату - пропускаем
		if next.Month() != r.Month || next.Day() != r.Day {
			continue
		}
		if !next.After(from) {
			next = next.AddDate(1, 0, 0)
		}
		for _, dur := range r.Times {
			candidates = append(candidates, next.Add(dur))
		}
	}

	for _, d := range t.Scheduling.Rule.Dates {
		if d.After(from) {
			candidates = append(candidates, d)
		}
	}

	if t.Scheduling.Rule.EvenOdd != nil {
		next := from.AddDate(0, 0, 1)
		for {
			if (next.Day()%2 == 0) == t.Scheduling.Rule.EvenOdd.IsEven {
				for _, dur := range t.Scheduling.Rule.EvenOdd.Times {
					candidates = append(candidates, midnight(next).Add(dur))
				}
				break
			}
			next = next.AddDate(0, 0, 1)
		}
	}

	// берём ближайший кандидат
	result := time.Time{}
	for _, c := range candidates {
		if c.After(from) && (result.IsZero() || c.Before(result)) {
			result = c
		}
	}
	return result
}

// midnight возвращает начало дня в той же локации
func midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
