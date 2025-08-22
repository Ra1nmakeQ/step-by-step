package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, errors.New("invalid data format")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, errors.New("invalid steps format")
	}

	activityType := parts[1]
	if activityType == "" {
		return 0, "", 0, errors.New("activity type cannot be empty")
	}

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, errors.New("invalid duration format")
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("steps must be positive")
	}

	if duration <= 0 {
		return 0, "", 0, errors.New("duration must be positive")
	}
	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0
	}
	resultDist := ((height * stepLengthCoefficient) * float64(steps)) / mInKm
	return resultDist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	hours := duration.Hours()
	speed := dist / hours
	return speed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activityType, duration, err := parseTraining(data)
	if err != nil {
		log.Println("Error parsing training:", err)
		return "", err
	}
	dist := distance(steps, height)

	speed := meanSpeed(steps, height, duration)

	var calories float64
	switch activityType {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", activityType)
	}

	if err != nil {
		log.Println("Calorie calculation error:", err)
		return "", err
	}

	durationHours := duration.Hours()
	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activityType,
		durationHours,
		dist,
		speed,
		calories,
	)

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, errors.New("the number of steps cannot be negative")
	}
	if weight <= 0 {
		return 0, errors.New("weight must be a positive number")
	}
	if height <= 0 {
		return 0, errors.New("growth must be a positive number")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be positive")
	}

	speed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	calories := (weight * speed * durationInMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("the number of steps cannot be negative")
	}
	if weight <= 0 {
		return 0, errors.New("weight must be a positive number")
	}
	if height <= 0 {
		return 0, errors.New("growth must be a positive number")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be positive")
	}

	speed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	calories := (weight * speed * durationInMinutes) / minInH

	calories *= walkingCaloriesCoefficient

	return calories, nil
}
