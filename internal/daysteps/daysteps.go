package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid data format")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, errors.New("invalid steps format")
	}
	if steps <= 0 {
		return 0, 0, errors.New("steps must be positive")
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, errors.New("invalid duration format")
	}
	if duration <= 0 {
		return 0, 0, errors.New("duration must be positive")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	numbOfSteps, durationOfWalk, err := parsePackage(data)
	if err != nil {
		log.Println("Error", err)
		return ""
	}
	if numbOfSteps <= 0 {
		return ""
	}
	distanceMeters := float64(numbOfSteps) * stepLength
	distanceKm := distanceMeters / mInKm

	calories, err := spentcalories.WalkingSpentCalories(numbOfSteps, weight, height, durationOfWalk)
	var result strings.Builder
	result.WriteString(fmt.Sprintf("Количество шагов: %d.\n", numbOfSteps))
	result.WriteString(fmt.Sprintf("Дистанция составила %.2f км.\n", distanceKm))
	result.WriteString(fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories))

	return result.String()
}
