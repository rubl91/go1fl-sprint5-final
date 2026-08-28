package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("неверное количество шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("неверный вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("неверный рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("некорректная длительность тренировки")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	caloriesCount := (weight * meanSpeed * duration.Minutes()) / minInH
	return caloriesCount * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("неверное количество шагов")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("неверный вес")
	}
	if height <= 0 {
		return 0, fmt.Errorf("неверный рост")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("некорректная длительность тренировки")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps < 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	return dist / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	stepDistance := float64(steps) * stepLength
	return stepDistance / float64(mInKm)
}
