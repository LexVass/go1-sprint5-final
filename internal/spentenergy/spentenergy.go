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
		return 0, fmt.Errorf("Количество шагов (%d) должно быть больше нуля", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Масса (%.2f) должна быть больше нуля", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("Высота (%.2f) должна быть больше нуля", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность ходьбы (%v) должна быть больше нуля", duration)
	}
	return MeanSpeed(steps, height, duration) * duration.Minutes() * weight / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Количество шагов (%d) должно быть больше нуля", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Масса (%.2f) должна быть больше нуля", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("Высота (%.2f) должна быть больше нуля", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность тренировки (%v) должна быть больше нуля", duration)
	}
	return MeanSpeed(steps, height, duration) * duration.Minutes() * weight / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if steps <= 0 || duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	return height * stepLengthCoefficient * float64(steps) / mInKm
}
