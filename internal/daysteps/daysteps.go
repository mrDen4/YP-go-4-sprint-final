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
	// TODO: реализовать функцию
	sliceData := strings.Split(data, ",")

	if len(sliceData) != 2 {
		return 0, 0, errors.New("ошибка в парсинге строки")
	}

	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return 0, 0, errors.New("ошибка в преобразовании типа шагов")
	}

	if steps <= 0 {
		return 0, 0, errors.New("кол-во шагов <= 0")
	}

	duration, err := time.ParseDuration(sliceData[1])
	if err != nil {
		return 0, 0, errors.New("ошибка в преобразовании типа шагов")
	}

	if duration <= 0 {
		return 0, 0, errors.New("время <= 0")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)

	if err != nil {
		log.Println("ошибка кол-ва шагов")
		return ""
	}

	distance := float64(steps) * stepLength / float64(mInKm)
	kkal, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
	}
	if steps <= 0 || distance == 0 || kkal == 0 {
		return ""
	}
	resultText := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, kkal)
	return resultText
}
