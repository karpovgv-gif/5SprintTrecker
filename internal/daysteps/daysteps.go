package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	datastringSlise := strings.Split(datastring, ",")
	if len(datastringSlise) != 2 {
		return errors.New("неверное значение в daysteps/Parse")
	}

	step, err := strconv.Atoi(datastringSlise[0])
	if err != nil {
		return fmt.Errorf("conversion error: %w", err)
	}
	if step <= 0 {
		return fmt.Errorf("conversion error: %w", err)
	}
	ds.Steps = step

	time, err := time.ParseDuration(datastringSlise[1])
	if err != nil {
		return fmt.Errorf("ошибка времени: %w", err)
	}
	if time <= 0 {
		return fmt.Errorf("ошибка времени: %w", err)
	}
	ds.Duration = time

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height) // Дистанция в км
	if dist <= 0 {
		return "", errors.New("неверная дистанция в ActionInfo")
	}

	// Калории при ходьбе
	walkColories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка рассчёта калорий для ходьбы в ActionInfo: %w", err)
	}
	if walkColories <= 0 {
		return "", errors.New("калорий меньше или ноль в ActionInfo")
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, walkColories), nil

}
