package daysteps

import (
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	list := strings.Split(datastring, ",")
	if len(list) != 2 {
		err = fmt.Errorf("len(list) != 2")
		return err
	}
	ds.Steps, err = strconv.Atoi(list[0])
	if ds.Steps <= 0 {
		err = fmt.Errorf("steps <= 0")
		return err
	}
	if err != nil {
		return err
	}
	ds.Duration, err = time.ParseDuration(list[1])
	if ds.Duration <= 0 {
		err = fmt.Errorf("duration <= 0")
		return err
	}
	if err != nil {
		return err
	}
	return nil
}

func (ds *DaySteps) ActionInfo() (string, error) {
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	if dist <= 0 {
		err := fmt.Errorf("distance <= 0")
		return "", err
	}
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories)

	return result, nil
}
