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

// WalkingSpentCalories вычисляет количество калорий, потраченных при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("the number of steps must be greater than zero, received %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("the weight must be greater than zero, received %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("the height must be greater than zero, received %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("the duration must be greater than zero, received %v", duration)
	}
	speed := MeanSpeed(steps, height, duration)
	if speed <= 0 {
		return 0, nil
	}
	durationInMinutes := duration.Minutes()
	baseCalories := (weight * speed * durationInMinutes) / minInH
	calories := baseCalories * walkingCaloriesCoefficient
	return calories, nil
}

// RunningSpentCalories вычисляет количество калорий, потраченных при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, fmt.Errorf("the number of steps must be greater than zero, received %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("the weight must be greater than zero, received %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("the height must be greater than zero, received %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("the duration must be greater than zero, received %v", duration)
	}
	speed := MeanSpeed(steps, height, duration)
	if speed <= 0 {
		return 0, nil
	}
	durationInMinutes := duration.Minutes()
	calories := (weight * speed * durationInMinutes) / minInH
	return calories, nil
}

// MeanSpeed вычисляет среднюю скорость в км/ч.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps < 0 {
		return 0
	}
	if duration <= 0 {
		return 0
	}
	dist := Distance(steps, height)
	hours := duration.Hours()
	return dist / hours
}

// Distance вычисляет дистанцию в километрах на основе количества шагов и роста.
func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient
	distanceInMeters := float64(steps) * stepLength
	distanceInKm := distanceInMeters / mInKm
	return distanceInKm
}
