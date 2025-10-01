package daysteps

import (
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
		return 0, 0, &strconv.NumError{Func: "parsePackage", Num: data, Err: strconv.ErrSyntax}
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, err
	}
	if steps <= 0 {
		return 0, 0, &strconv.NumError{Func: "parsePackage", Num: parts[0], Err: strconv.ErrRange}
	}
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return 0, 0, err
	}
	if duration <= 0 {
		return 0, 0, &strconv.NumError{Func: "parsePackage", Num: parts[1], Err: strconv.ErrRange}
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println("Ошибка парсинга данных:", err)
		return ""
	}
	if steps <= 0 {
		log.Println("Количество шагов должно быть больше 0")
		return ""
	}
	distMeters := float64(steps) * stepLength
	distKm := distMeters / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println("Ошибка расчета калорий:", err)
		return ""
	}
	result := "Количество шагов: " + strconv.Itoa(steps) + ".\n"
	result += "Дистанция составила " + strconv.FormatFloat(distKm, 'f', 2, 64) + " км.\n"
	result += "Вы сожгли " + strconv.FormatFloat(calories, 'f', 2, 64) + " ккал.\n"
	return result
}
