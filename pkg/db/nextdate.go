package db

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("пустое правило повторения")
	}
	date, err := time.Parse("20060102", dstart)
	if err != nil {
		return "", errors.New("неверный формат даты")
	}
	parts := strings.Split(repeat, " ")
	if len(parts) == 0 {
		return "", errors.New("неверный формат правила")
	}
	if parts[0] != "d" && parts[0] != "y" {
		return "", errors.New("неподдерживаемый формат правила")
	}

	if parts[0] == "d" {
		if len(parts) < 2 {
			return "", errors.New("не указан интервал в днях")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", err
		}
		if days <= 0 || days > 400 {
			return "", errors.New("интервал дней должен быть от 1 до 400")
		}

		nextDate := date.AddDate(0, 0, days)
		for nextDate.Before(now) || nextDate.Equal(now) {
			nextDate = nextDate.AddDate(0, 0, days)
		}

		return nextDate.Format("20060102"), nil
	}

	if parts[0] == "y" {
		nextDate := date.AddDate(1, 0, 0)
		for nextDate.Before(now) || nextDate.Equal(now) {
			nextDate = nextDate.AddDate(1, 0, 0)
		}
		return nextDate.Format("20060102"), nil
	}

	return "", errors.New("неподдерживаемый формат правила")
}
