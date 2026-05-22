package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", nil
	}

	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("error parse day start: %w", err)
	}

	parts := strings.Split(repeat, " ")
	rule := parts[0]

	if rule != "y" && rule != "d" {
		return "", fmt.Errorf("ожидается d или y, получено '%s'", rule)
	}

	var nextDate time.Time

	if rule == "d" {
		if len(parts) < 2 {
			return "", fmt.Errorf("для правила 'd' требуется аргумент")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", fmt.Errorf("ошибка преобразования числа дней")
		}
		if interval > 400 {
			return "", fmt.Errorf("d должно быть меньше 400")
		}
		if interval <= 0 {
			return "", fmt.Errorf("d должно быть положительным числом")
		}

		nextDate = date
		nextDate = nextDate.AddDate(0, 0, interval)
		for {
			if nextDate.After(now) {
				break
			}
			nextDate = nextDate.AddDate(0, 0, interval)
		}
	}

	if rule == "y" {
		nextDate = date
		nextDate = nextDate.AddDate(1, 0, 0)
		for {
			if nextDate.After(now) {
				break
			}
			nextDate = nextDate.AddDate(1, 0, 0)
		}
	}

	return nextDate.Format(DateFormat), nil
}

func NextDayHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeatStr := r.FormValue("repeat")

	if nowStr == "" {
		http.Error(w, "Parameter 'now' is required", http.StatusBadRequest)
		return
	}
	if dateStr == "" {
		http.Error(w, "Parameter 'date' is required", http.StatusBadRequest)
		return
	}
	if repeatStr == "" {
		http.Error(w, "Parameter 'repeat' is required", http.StatusBadRequest)
		return
	}

	now, err := time.Parse(DateFormat, nowStr)
	if err != nil {
		http.Error(w, fmt.Sprintf("Invalid 'now' date format: %v", err), http.StatusBadRequest)
		return
	}

	nextDate, err := NextDate(now, dateStr, repeatStr)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(nextDate))
}
