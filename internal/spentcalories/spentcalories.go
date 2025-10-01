package spentcalories

import (
	"errors"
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
		return 0, "", 0, &strconv.NumError{Func: "parseTraining", Num: data, Err: strconv.ErrSyntax}
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, &strconv.NumError{Func: "parseTraining", Num: parts[0], Err: strconv.ErrRange}
	}
	actType := strings.TrimSpace(parts[1])
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}
	if duration <= 0 {
		return 0, "", 0, &strconv.NumError{Func: "parseTraining", Num: parts[1], Err: strconv.ErrRange}
	}
	return steps, actType, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLenght := height * stepLengthCoefficient
	distMeters := float64(steps) * stepLenght
	return distMeters / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	return dist / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, actType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	var calories float64
	var dist float64
	var speed float64
	switch actType {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	dist = distance(steps, height)
	speed = meanSpeed(steps, height, duration)
	result := "Тип тренировки: " + actType + "\n"
	result += "Длительность: " + strconv.FormatFloat(duration.Hours(), 'f', 2, 64) + " ч.\n"
	result += "Дистанция: " + strconv.FormatFloat(dist, 'f', 2, 64) + " км.\n"
	result += "Скорость: " + strconv.FormatFloat(speed, 'f', 2, 64) + " км/ч\n"
	result += "Сожгли калорий: " + strconv.FormatFloat(calories, 'f', 2, 64) + "\n"
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, &strconv.NumError{Func: "RunningSpentCalories", Num: strconv.Itoa(steps), Err: strconv.ErrRange}
	}
	if weight <= 0 {
		return 0, &strconv.NumError{Func: "RunningSpentCalories", Num: strconv.FormatFloat(weight, 'f', -1, 64), Err: strconv.ErrRange}
	}
	if height <= 0 {
		return 0, &strconv.NumError{Func: "RunningSpentCalories", Num: strconv.FormatFloat(height, 'f', -1, 64), Err: strconv.ErrRange}
	}
	if duration <= 0 {
		return 0, &strconv.NumError{Func: "RunningSpentCalories", Num: duration.String(), Err: strconv.ErrRange}
	}
	speed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	calories := (weight * speed * durationMinutes) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, &strconv.NumError{Func: "WalkingSpentCalories", Num: strconv.Itoa(steps), Err: strconv.ErrRange}
	}
	if weight <= 0 {
		return 0, &strconv.NumError{Func: "WalkingSpentCalories", Num: strconv.FormatFloat(weight, 'f', -1, 64), Err: strconv.ErrRange}
	}
	if height <= 0 {
		return 0, &strconv.NumError{Func: "WalkingSpentCalories", Num: strconv.FormatFloat(height, 'f', -1, 64), Err: strconv.ErrRange}
	}
	if duration <= 0 {
		return 0, &strconv.NumError{Func: "WalkingSpentCalories", Num: duration.String(), Err: strconv.ErrRange}
	}
	speed := meanSpeed(steps, height, duration)
	durationMinutes := duration.Minutes()
	calories := (weight * speed * durationMinutes * walkingCaloriesCoefficient) / minInH
	return calories, nil
}
