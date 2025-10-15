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
		err := fmt.Errorf("steps <= 0")
		return 0, err
	}
	if weight <= 0 {
		err := fmt.Errorf("weight <= 0")
		return 0, err
	}
	if height <= 0 {
		err := fmt.Errorf("height <= 0")
		return 0, err
	}
	if duration <= 0 {
		err := fmt.Errorf("duration <= 0")
		return 0, err
	}
	averageSpeed := MeanSpeed(steps, height, duration)
	durationMinute := duration.Minutes()
	calories := (weight * averageSpeed * durationMinute) / minInH
	result := calories * walkingCaloriesCoefficient
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		err := fmt.Errorf("steps <= 0")
		return 0, err
	}
	if weight <= 0 {
		err := fmt.Errorf("weight <= 0")
		return 0, err
	}
	if height <= 0 {
		err := fmt.Errorf("height <= 0")
		return 0, err
	}
	if duration <= 0 {
		err := fmt.Errorf("duration <= 0")
		return 0, err
	}
	averageSpeed := MeanSpeed(steps, height, duration)
	durationMinute := duration.Minutes()
	result := (weight * averageSpeed * durationMinute) / minInH
	return result, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	durationHour := duration.Hours()
	result := dist / durationHour
	return result
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	dist := float64(steps) * stepLength
	result := float64(dist) / mInKm
	return result
}
