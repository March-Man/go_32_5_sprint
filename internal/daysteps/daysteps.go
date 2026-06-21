package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps содержит все данные о дневной прогулке пользователя.
type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse парсит строку с данными о прогулке и заполняет поля структуры DaySteps
func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("invalid data format: expected ‘steps,duration’, received '%s'", datastring)
	}
	stepsStr := parts[0]
	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("error parsing steps count ‘%s’: %w", stepsStr, err)
	}
	if steps <= 0 {
		return fmt.Errorf("the number of steps must be greater than zero, received %d", steps)
	}
	ds.Steps = steps

	durationStr := strings.TrimSpace(parts[1])
	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("Error parsing duration ‘%s’: %w", durationStr, err)
	}
	if duration <= 0 {
		return fmt.Errorf("The duration must be greater than zero, received %v", duration)
	}
	ds.Duration = duration
	return nil
}

// ActionInfo формирует и возвращает строку с информацией о прогулке
func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		dist,
		calories)
	return result, nil
}
