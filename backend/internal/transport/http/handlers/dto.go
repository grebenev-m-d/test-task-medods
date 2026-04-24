package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Scheduling  schedulingDTO     `json:"scheduling"`
}

type schedulingDTO struct {
	Rule       *ruleDTO   `json:"rule,omitempty"`
	RunAt      *time.Time `json:"run_at,omitempty"`
	DeadlineAt *time.Time `json:"deadline_at,omitempty"`
	Duration   *int       `json:"duration,omitempty"`
}

type ruleDTO struct {
	Daily   []dailyRuleDTO   `json:"daily,omitempty"`
	Weekly  []weeklyRuleDTO  `json:"weekly,omitempty"`
	Monthly []monthlyRuleDTO `json:"monthly,omitempty"`
	Yearly  []yearlyRuleDTO  `json:"yearly,omitempty"`
	Dates   []time.Time      `json:"dates,omitempty"`
	EvenOdd *evenOddRuleDTO  `json:"even_odd,omitempty"`
}

type dailyRuleDTO struct {
	EveryDays int   `json:"every_days"`
	Times     []int `json:"times"` // минуты от начала дня
}

type weeklyRuleDTO struct {
	Weekday int   `json:"weekday"` // 0=Sunday
	Times   []int `json:"times"`
}

type monthlyRuleDTO struct {
	Day   int   `json:"day"`
	Times []int `json:"times"`
}

type yearlyRuleDTO struct {
	Month int   `json:"month"`
	Day   int   `json:"day"`
	Times []int `json:"times"`
}

type evenOddRuleDTO struct {
	IsEven bool  `json:"is_even"`
	Times  []int `json:"times"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Scheduling  schedulingDTO     `json:"scheduling"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Scheduling:  schedulingToDTO(task.Scheduling),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

func schedulingToDTO(s taskdomain.Scheduling) schedulingDTO {
	dto := schedulingDTO{
		RunAt:      s.RunAt,
		DeadlineAt: s.DeadlineAt,
		Duration:   s.Duration,
	}
	if s.Rule != nil {
		dto.Rule = ruleToDTO(s.Rule)
	}
	return dto
}

func ruleToDTO(r *taskdomain.Rule) *ruleDTO {
	dto := &ruleDTO{
		Dates: r.Dates,
	}
	for _, d := range r.Daily {
		dto.Daily = append(dto.Daily, dailyRuleDTO{
			EveryDays: d.EveryDays,
			Times:     durationsToMinutes(d.Times),
		})
	}
	for _, w := range r.Weekly {
		dto.Weekly = append(dto.Weekly, weeklyRuleDTO{
			Weekday: int(w.Weekday),
			Times:   durationsToMinutes(w.Times),
		})
	}
	for _, m := range r.Monthly {
		dto.Monthly = append(dto.Monthly, monthlyRuleDTO{
			Day:   m.Day,
			Times: durationsToMinutes(m.Times),
		})
	}
	for _, y := range r.Yearly {
		dto.Yearly = append(dto.Yearly, yearlyRuleDTO{
			Month: int(y.Month),
			Day:   y.Day,
			Times: durationsToMinutes(y.Times),
		})
	}
	if r.EvenOdd != nil {
		dto.EvenOdd = &evenOddRuleDTO{
			IsEven: r.EvenOdd.IsEven,
			Times:  durationsToMinutes(r.EvenOdd.Times),
		}
	}
	return dto
}

func schedulingFromDTO(dto schedulingDTO) taskdomain.Scheduling {
	s := taskdomain.Scheduling{
		RunAt:      dto.RunAt,
		DeadlineAt: dto.DeadlineAt,
		Duration:   dto.Duration,
	}
	if dto.Rule != nil {
		s.Rule = ruleFromDTO(dto.Rule)
	}
	return s
}

func ruleFromDTO(dto *ruleDTO) *taskdomain.Rule {
	r := &taskdomain.Rule{Dates: dto.Dates}
	for _, d := range dto.Daily {
		r.Daily = append(r.Daily, taskdomain.DailyRule{
			EveryDays: d.EveryDays,
			Times:     minutesToDurations(d.Times),
		})
	}
	for _, w := range dto.Weekly {
		r.Weekly = append(r.Weekly, taskdomain.WeeklyRule{
			Weekday: time.Weekday(w.Weekday),
			Times:   minutesToDurations(w.Times),
		})
	}
	for _, m := range dto.Monthly {
		r.Monthly = append(r.Monthly, taskdomain.MonthlyRule{
			Day:   m.Day,
			Times: minutesToDurations(m.Times),
		})
	}
	for _, y := range dto.Yearly {
		r.Yearly = append(r.Yearly, taskdomain.YearlyRule{
			Month: time.Month(y.Month),
			Day:   y.Day,
			Times: minutesToDurations(y.Times),
		})
	}
	if dto.EvenOdd != nil {
		r.EvenOdd = &taskdomain.EvenOddRule{
			IsEven: dto.EvenOdd.IsEven,
			Times:  minutesToDurations(dto.EvenOdd.Times),
		}
	}
	return r
}

func durationsToMinutes(durations []time.Duration) []int {
	mins := make([]int, len(durations))
	for i, d := range durations {
		mins[i] = int(d.Minutes())
	}
	return mins
}

func minutesToDurations(mins []int) []time.Duration {
	durations := make([]time.Duration, len(mins))
	for i, m := range mins {
		durations[i] = time.Duration(m) * time.Minute
	}
	return durations
}
