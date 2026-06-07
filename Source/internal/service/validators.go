package service

import (
	"math"
	"regexp"
	"strings"
)

var emailRE = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func required(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return badRequest("Поле '%s' обязательно для заполнения.", field)
	}
	return nil
}

func validEmail(email string) error {
	if !emailRE.MatchString(email) {
		return badRequest("Поле 'email' должно содержать корректный адрес электронной почты.")
	}
	return nil
}

func positive(dimensions map[string]float64, key string) (float64, error) {
	value, ok := dimensions[key]
	if !ok || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return 0, badRequest("Поле '%s' должно быть положительным числом.", key)
	}
	return value, nil
}

func round2(value float64) float64 {
	return math.Round(value*100) / 100
}

func valuePtr(value float64) *float64 {
	v := value
	return &v
}
