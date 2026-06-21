package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Training содержит все данные о тренировке пользователя.
type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse парсит строку с данными о тренировке и заполняет поля структуры.
func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("invalid data format: expected ‘steps,workout_type,duration’, received '%s'", datastring)
	}
	stepsStr := strings.TrimSpace(parts[0])
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("steps count parsing error '%s': %w", stepsStr, err)
	}
	if steps <= 0 {
		return fmt.Errorf("the number of steps must be greater than zero, received %d", steps)
	}
	t.Steps = steps
	trainingType := strings.TrimSpace(parts[1])
	if trainingType == "" {
		return fmt.Errorf("workout type cannot be empty")
	}
	t.TrainingType = trainingType
	durationStr := strings.TrimSpace(parts[2])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("duration parsing error '%s': %w", durationStr, err)
	}
	if duration <= 0 {
		return fmt.Errorf("the duration must be greater than zero, received %v", duration)
	}
	t.Duration = duration
	return nil
}

// ActionInfo формирует и возвращает строку с информацией о тренировке.
func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	default:
		return "", fmt.Errorf("unknown workout type: %s", t.TrainingType)
	}
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		dist,
		speed,
		calories)
	return result, nil
}
