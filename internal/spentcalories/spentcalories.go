package spentcalories

import (
	"fmt"
	"log"
	"strconv"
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

	dataSlice := make([]string, 0, 3)
	var value string

	for _, v := range data {
		if v == ',' {
			dataSlice = append(dataSlice, value)
			value = ""
			continue
		}
		value += string(v)
	}
	dataSlice = append(dataSlice, value)
	if len(dataSlice) != 3 {
		return 0, "", 0, fmt.Errorf("Неверный формат - неправильное количество параметров")
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("Неверный формат шагов")
	} else if steps <= 0 {
		return 0, "", 0, fmt.Errorf("Шаги меньше или равны нулю")
	}

	duration, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("Неверный формат продолжительности")
	} else if duration <= 0 {
		return 0, "", 0, fmt.Errorf("Продолжительность меньше или равна нулю")
	}

	return steps, dataSlice[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	stMulLen := float64(steps) * stepLength
	return stMulLen / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := distance(steps, height)
	return distance / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, trainingType, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}
	switch trainingType {
	case "Ходьба":
		distance := distance(steps, height)
		meanSpeed := meanSpeed(steps, height, duration)
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", trainingType, float64(duration.Hours()), distance, meanSpeed, calories), nil
	case "Бег":
		distance := distance(steps, height)
		meanSpeed := meanSpeed(steps, height, duration)
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", trainingType, float64(duration.Hours()), distance, meanSpeed, calories), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Колличество шагов меньше или равно нулю")
	} else if weight <= 0 {
		return 0, fmt.Errorf("Вес меньше или равен нулю")
	} else if height <= 0 {
		return 0, fmt.Errorf("Рост меньше или равен нулю")
	} else if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность меньше или равна нулю")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	wtAspdDur := weight * meanSpeed * duration.Minutes()

	return wtAspdDur / float64(minInH), nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Колличество шагов меньше или равно нулю")
	} else if weight <= 0 {
		return 0, fmt.Errorf("Вес меньше или равен нулю")
	} else if height <= 0 {
		return 0, fmt.Errorf("Рост меньше или равен нулю")
	} else if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность меньше или равна нулю")
	}

	meanSpeed := meanSpeed(steps, height, duration)
	wtAspdDur := weight * meanSpeed * duration.Minutes()
	return (wtAspdDur / float64(minInH)) * walkingCaloriesCoefficient, nil
}
