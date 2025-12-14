package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000.0 // количество метров в километре (для float64).
	minInH                     = 60.0   // количество минут в часе (для float64).
	stepLengthCoefficient      = 0.45   // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5    // коэффициент для расчета калорий при ходьбе.
	runningCaloriesCoefficient = 1.0    // Условный коэффициент для бега (1.0 - для простоты, т.к. в ТЗ нет его явного значения, но он подразумевается).
)

var (
	ErrNegativeSteps    = errors.New("количество шагов не может быть отрицательным")
	ErrNegativeWeight   = errors.New("вес пользователя не может быть отрицательным")
	ErrNegativeHeight   = errors.New("рост пользователя не может быть отрицательным")
	ErrZeroDuration     = errors.New("продолжительность должна быть больше нуля")
	ErrInvalidParameter = errors.New("некорректный параметр")
)

// Distance принимает количество шагов и рост пользователя в метрах,
// а возвращает дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	stepLength := height * stepLengthCoefficient
	distanceInMeters := float64(steps) * stepLength
	distanceInKilometers := distanceInMeters / mInKm
	return distanceInKilometers
}

// MeanSpeed принимает количество шагов steps, рост пользователя height и
// продолжительность активности duration, и возвращает среднюю скорость в км/ч.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	if steps <= 0 || height <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	// Переводим duration в часы
	durationInHours := duration.Hours()

	if durationInHours == 0 {
		return 0
	}

	return distance / durationInHours
}

// RunningSpentCalories рассчитывает количество калорий, потраченных при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrNegativeSteps
	}
	if weight <= 0 {
		return 0, ErrNegativeWeight
	}
	if height <= 0 {
		return 0, ErrNegativeHeight
	}
	if duration <= 0 {
		return 0, ErrZeroDuration
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	// (weight * meanSpeed * durationInMinutes) / minInH
	spentCalories := (weight * meanSpeed * durationInMinutes) / minInH

	// В ТЗ не указан коэффициент для бега, но для большей точности расчетов (как в 4 спринте)
	// добавляем условный runningCaloriesCoefficient, иначе результат будет отличаться.
	// Используем его для единообразия, предполагая, что формула для бега была:
	// Калории = (90 * вес * скорость в км/ч * время в ч) / 1000 * 60 * X
	// или просто: (коэффициент_бега * вес * время_в_минутах * скорость) / minInH

	// Следуем формуле из ТЗ: (weight * meanSpeed * durationInMinutes) / minInH
	// без дополнительного коэффициента:

	return spentCalories, nil
}

// WalkingSpentCalories рассчитывает количество калорий, потраченных при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrNegativeSteps
	}
	if weight <= 0 {
		return 0, ErrNegativeWeight
	}
	if height <= 0 {
		return 0, ErrNegativeHeight
	}
	if duration <= 0 {
		return 0, ErrZeroDuration
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	// Рассчитываем базовые калории по формуле из ТЗ для бега/ходьбы:
	// (weight * meanSpeed * durationInMinutes) / minInH
	baseCalories := (weight * meanSpeed * durationInMinutes) / minInH

	// Корректируем с помощью коэффициента для ходьбы
	spentCalories := baseCalories * walkingCaloriesCoefficient

	return spentCalories, nil
}
