package spentcalories

import (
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

// parseTraining парсит строку с данными о тренировке.
// Принимает строку формата "шаги,вид_активности,продолжительность" (например, "3456,Ходьба,3h00m").
// Возвращает количество шагов, тип активности, длительность и ошибку, если формат данных неверен.
func parseTraining(data string) (int, string, time.Duration, error) {
	d := strings.Split(data, ",")
	if len(d) != 3 {
		return 0, "", 0, fmt.Errorf("В строке должно быть 3 элемента - шаги, вид активности и время!")
	}

	steps, err := strconv.Atoi(d[0])
	if err != nil {
		return 0, "", 0, err
	}

	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("Количество шагов должно быть больше нуля!")
	}

	duration, err := time.ParseDuration(d[2])
	if err != nil {
		return 0, "", 0, err
	}

	typeOfActivity := d[1]

	return steps, typeOfActivity, duration, nil
}

// distance рассчитывает дистанцию (в км), пройденную за тренировку.
func distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0
	}
	if height <= 0 {
		return 0
	}

	distanceKM := float64(steps) * stepLengthCoefficient * float64(height) / float64(mInKm)
	return distanceKM
}

// meanSpeed рассчитывает среднюю скорость движения (в км/ч) за время тренировки.
func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	hours := duration.Hours()

	return distance(steps, height) / hours
}

// TrainingInfo принимает строку с данными и параметры пользователя, возвращая итоговый отчет о тренировке.
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, typeOfActivity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var calories float64
	var dist float64
	var speed float64

	switch typeOfActivity {
	case "Бег":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			fmt.Println(err)
			return "", err
		}
	case "Ходьба":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			fmt.Println(err)
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	dur := duration.Hours()

	return fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f ",
		typeOfActivity, dur, dist, speed, calories,
	), nil
}

// RunningSpentCalories рассчитывает количество сожженных калорий при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Количество шагов должно быть больше нуля!")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Рост должен быть больше нуля!")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Вес должен быть больше нуля!")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность должна быть больше нуля!")
	}

	speed := meanSpeed(steps, height, duration)
	minutes := duration.Minutes()

	calories := weight * minutes * speed / float64(minInH)

	return calories, nil
}

// WalkingSpentCalories рассчитывает количество сожженных калорий при ходьбе с учетом специального коэффициента.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Количество шагов должно быть больше нуля!")
	}
	if height <= 0 {
		return 0, fmt.Errorf("Рост должен быть больше нуля!")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("Вес должен быть больше нуля!")
	}
	if duration <= 0 {
		return 0, fmt.Errorf("Продолжительность должна быть больше нуля!")
	}

	minutes := duration.Minutes()
	speed := meanSpeed(steps, height, duration)

	calories := weight * minutes * speed / float64(minInH)

	return calories * walkingCaloriesCoefficient, nil
}
