package daysteps

import (
	"fmt"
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

// parsePackage парсит строку с данными о тренировке.
// Принимает строку формата "шаги,длительность" (например, "678,0h50m").
// Возвращает количество шагов (int), продолжительность (time.Duration) и ошибку (error),
// если формат строки неверен или данные некорректны.
func parsePackage(data string) (int, time.Duration, error) {
	d := strings.Split(data, ",")
	if len(d) != 2 {
		return 0, 0, fmt.Errorf("В строке должно быть 2 элемента - шаги и время!")
	}

	steps, err := strconv.Atoi(d[0])
	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("Количество шагов должно быть больше нуля!")
	}

	duration, err := time.ParseDuration(d[1])
	if err != nil {
		return 0, 0, err
	}

	return steps, duration, nil
}

// DayActionInfo парсит данные об активности, рассчитывает пройденную дистанцию,
// количество сожженных калорий и возвращает итоговую информационную строку.
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		return ""
	}

	distanceM := stepLength * float64(steps)
	distanceKM := distanceM / float64(mInKm)

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.",
		steps, distanceKM, calories,
	)
}
