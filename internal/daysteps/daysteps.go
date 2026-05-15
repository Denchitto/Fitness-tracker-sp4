package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"Fitness-tracker-sp4/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {

	dataSlice := make([]string, 0, 2)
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
	if len(dataSlice) != 2 {
		return 0, 0, fmt.Errorf("Неверный формат - неправильное количество параметров")
	}

	/* // Парсинг без strconv. Не знаю насколько это эффективно
	var steps int
	for i, num := range dataSlice[0] {
		if num >= 48 && num <= 57 {
			d := 1
			for k := 1; k != len(dataSlice[0])-i; k++ {
				d *= 10
			}
			steps += int(num-48) * (d)
		} else {
			return 0, 0, fmt.Errorf("Неверный формат шагов")
		}
	}
	*/

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return 0, 0, fmt.Errorf("Неверный формат шагов")
	} else if steps <= 0 {
		return 0, 0, fmt.Errorf("Шаги меньше или равны нулю")
	}

	duration, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return 0, 0, fmt.Errorf("Неверный формат продолжительности")
	} else if duration <= 0 {
		return 0, 0, fmt.Errorf("Продолжительность меньше или равну нулю")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {

	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return fmt.Sprintln(err)
	} else if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return ""
	}

	distance := float64(steps) * stepLength / mInKm

	callories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distance, callories)
}
