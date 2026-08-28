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
	trimedString := strings.Split(datastring, ",")
	if len(trimedString) != 3 {
		return fmt.Errorf("неверное количество параметров тренировки")
	}
	steps, err := strconv.Atoi(trimedString[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return fmt.Errorf("некорректное количество шагов")
	}
	t.Steps = steps
	t.TrainingType = trimedString[1]
	duration, err := time.ParseDuration(trimedString[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return fmt.Errorf("некорректная длительность тренировки")
	}
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	switch t.TrainingType {
	case "Ходьба":
		spentCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		s := fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, meanSpeed, spentCalories,
		)
		return s, nil
	case "Бег":
		spentCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
		s := fmt.Sprintf(
			"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
			t.TrainingType, t.Duration.Hours(), distance, meanSpeed, spentCalories,
		)
		return s, nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}
