package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("Неправильное количество данных: %d из необходимых 3", len(parts))
	}
	stepsCount, err1 := strconv.Atoi(parts[0])
	if err1 != nil {
		return err1
	}
	if stepsCount <= 0 {
		return fmt.Errorf("Количество шагов (%d) должно быть больше нуля", stepsCount)
	}
	t.Steps = stepsCount
	dur, err2 := time.ParseDuration(parts[2])
	if err2 != nil {
		return err2
	}
	if dur <= 0 {
		return fmt.Errorf("Продолжительность активности (%v) должна быть больше нуля", dur)
	}
	t.Duration = dur
	t.TrainingType = parts[1]
	return nil
}

func (t Training) ActionInfo() (string, error) {
	switch t.TrainingType {
	case "Ходьба":
		l, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			t.TrainingType,
			t.Duration.Hours(),
			spentenergy.Distance(t.Steps, t.Height),
			spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration),
			l), nil
	case "Бег":
		l, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			t.TrainingType,
			t.Duration.Hours(),
			spentenergy.Distance(t.Steps, t.Height),
			spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration),
			l), nil

	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
