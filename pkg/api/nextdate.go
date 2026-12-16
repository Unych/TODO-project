package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Unych/TODO-project/pkg/db"
)

func NextDate(now time.Time, dstart, repeat string) (string, error) {
	date, err := time.Parse(db.DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid date: %w", err)
	}

	parts := strings.Fields(repeat)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	years, days := 0, 0
	switch {
	case len(parts) == 2 && parts[0] == "w":
		return nextCalendarDate(today, date, parts)
	case (len(parts) == 2 || len(parts) == 3) && parts[0] == "m":
		return nextCalendarDate(today, date, parts)
	case len(parts) == 1 && parts[0] == "y":
		years = 1
	case len(parts) == 2 && parts[0] == "d":
		days, err = strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", fmt.Errorf("interval must be between 1 and 400 days")
		}
	default:
		return "", fmt.Errorf("invalid or unsupported repeat rule")
	}

	for {
		date = date.AddDate(years, 0, days)
		if date.Year() > 9999 {
			return "", fmt.Errorf("date out of range")
		}
		if date.After(today) {
			return date.Format(db.DateFormat), nil
		}
	}
}

func parseNumbers(list string, min, max int) (map[int]bool, error) {
	numbers := make(map[int]bool)
	for _, value := range strings.Split(list, ",") {
		n, err := strconv.Atoi(value)
		if err != nil || n == 0 || n < min || n > max || strings.HasPrefix(value, "+") {
			return nil, fmt.Errorf("invalid repeat value: %s", value)
		}
		numbers[n] = true
	}
	return numbers, nil
}

func nextCalendarDate(today, date time.Time, parts []string) (string, error) {
	if date.Before(today) {
		date = today
	}
	if parts[0] == "w" {
		weekdays, err := parseNumbers(parts[1], 1, 7)
		if err != nil {
			return "", err
		}
		for i := 1; i <= 7; i++ {
			next := date.AddDate(0, 0, i)
			day := int(next.Weekday())
			if day == 0 {
				day = 7
			}
			if weekdays[day] && next.Year() <= 9999 {
				return next.Format(db.DateFormat), nil
			}
		}
		return "", fmt.Errorf("date out of range")
	}

	days, err := parseNumbers(parts[1], -2, 31)
	if err != nil {
		return "", err
	}
	var months map[int]bool
	if len(parts) == 3 {
		months, err = parseNumbers(parts[2], 1, 12)
		if err != nil {
			return "", err
		}
	}
	// The longest gap between leap days is eight years.
	until := date.AddDate(8, 0, 0)
	for date.Before(until) {
		date = date.AddDate(0, 0, 1)
		if date.Year() > 9999 {
			break
		}
		if months != nil && !months[int(date.Month())] {
			continue
		}
		last := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if days[date.Day()] || (days[-1] && date.Day() == last) || (days[-2] && date.Day() == last-1) {
			return date.Format(db.DateFormat), nil
		}
	}
	return "", fmt.Errorf("no matching date")
}

func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	now := time.Now()
	if value := r.FormValue("now"); value != "" {
		var err error
		now, err = time.Parse(db.DateFormat, value)
		if err != nil {
			http.Error(w, "invalid current date", http.StatusBadRequest)
			return
		}
	}

	date, err := NextDate(now, r.FormValue("date"), r.FormValue("repeat"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	fmt.Fprint(w, date)
}
