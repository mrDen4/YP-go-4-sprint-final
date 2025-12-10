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
	// TODO: реализовать функцию
	sliceData := strings.Split(data, ",")

	if len(sliceData) != 3 {
		return 0, "", 0, errors.New("ошибка в парсинге строки")
	}

	steps, err := strconv.Atoi(sliceData[0])
	if err != nil {
		return 0, "", 0, errors.New("ошибка в преобразовании типа шагов")
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("кол-во шагов <= 0")
	}

	typeActive := sliceData[1]

	duration, err := time.ParseDuration(sliceData[2])
	if err != nil {
		return 0, "", 0, errors.New("ошибка в преобразовании времени")
	}

	if duration <= 0 {
		return 0, "", 0, errors.New("продолжительность должна быть больше 0")
	}

	return steps, typeActive, duration, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	return ((height * stepLengthCoefficient) * float64(steps)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	hours := duration.Hours()

	return distance / hours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps, typeActive, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}
	switch typeActive {
	case "Бег":
		distance := distance(steps, height)
		meanSpeed := meanSpeed(steps, height, duration)
		RunningSpentCalories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println("Ошибка в расчете каллорий")
			return "", errors.New("что-то пошло не так")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeActive, duration.Hours(), distance, meanSpeed, RunningSpentCalories), nil

	case "Ходьба":
		distance := distance(steps, height)
		meanSpeed := meanSpeed(steps, height, duration)
		RunningSpentCalories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println("Ошибка в расчете каллорий")
			return "", errors.New("что-то пошло не так")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeActive, duration.Hours(), distance, meanSpeed, RunningSpentCalories), nil
	}
	return "", errors.New("неизвестный тип тренировки")
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("количество шагов <= 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес <= 0")
	}
	if height <= 0 {
		return 0, errors.New("рост <= 0")
	}
	if duration <= 0 {
		return 0, errors.New("время бега <= 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := float64(duration) / float64(time.Minute)

	return weight * meanSpeed * durationInMinutes / float64(minInH), nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("количество шагов <= 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес <= 0")
	}
	if height <= 0 {
		return 0, errors.New("рост <= 0")
	}
	if duration <= 0 {
		return 0, errors.New("время бега <= 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)

	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / float64(minInH) * walkingCaloriesCoefficient, nil
}
