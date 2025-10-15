package trainings

import (
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	list := strings.Split(datastring, ",")
	if len(list) != 3 {
		err = fmt.Errorf("len(list) != 3")
		return err
	}

	t.Steps, err = strconv.Atoi(list[0])
	if t.Steps <= 0 {
		err = fmt.Errorf("steps <= 0")
		return err
	}
	if err != nil {
		return err
	}
	t.TrainingType = list[1]
	t.Duration, err = time.ParseDuration(list[2])
	if t.Duration <= 0 {
		err = fmt.Errorf("duration <= 0")
		return err
	}
	if err != nil {
		return err
	}
	return nil
}

func (t *Training) ActionInfo() (string, error) {
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	durationHour := t.Duration.Hours()

	if t.TrainingType == "Бег" {
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, durationHour, dist, speed, calories)
		return result, nil
	} else if t.TrainingType == "Ходьба" {
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, durationHour, dist, speed, calories)
		return result, nil
	} else {
		err := fmt.Errorf("unknown training type: %s", t.TrainingType)
		return "", err
	}
}
