package daysteps

import (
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
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("Неправильное количество данных: %d из необходимых 2", len(parts))
	}
	stepsCount, err1 := strconv.Atoi(parts[0])
	if err1 != nil {
		return err1
	}
	if stepsCount <= 0 {
		return fmt.Errorf("Количество шагов (%d) должно быть больше нуля", stepsCount)
	}
	ds.Steps = stepsCount
	dur, err2 := time.ParseDuration(parts[1])
	if err2 != nil {
		return err2
	}
	if dur <= 0 {
		return fmt.Errorf("Продолжительность активности (%v) должна быть больше нуля", dur)
	}
	ds.Duration = dur
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distantionKm := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	kcal, err2 := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err2 != nil {
		return "", err2
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distantionKm, kcal), nil
}
