package model

import (
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
)

const MonthLayout = "01-2006"

var monthRE = regexp.MustCompile(`^(0[1-9]|1[0-2])-\d{4}$`)

type Subscription struct {
	ID          uuid.UUID
	ServiceName string
	Price       int
	UserID      uuid.UUID
	StartDate   time.Time
	EndDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func ParseMonth(value string) (time.Time, error) {
	if !monthRE.MatchString(value) {
		return time.Time{}, fmt.Errorf("date must use MM-YYYY format")
	}
	parsed, err := time.ParseInLocation(MonthLayout, value, time.UTC)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse month: %w", err)
	}
	return MonthStart(parsed), nil
}

func FormatMonth(value time.Time) string {
	return value.In(time.UTC).Format(MonthLayout)
}

func MonthStart(value time.Time) time.Time {
	utc := value.In(time.UTC)
	return time.Date(utc.Year(), utc.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func MonthsInclusive(from, to time.Time) int {
	from = MonthStart(from)
	to = MonthStart(to)
	if to.Before(from) {
		return 0
	}
	return (to.Year()-from.Year())*12 + int(to.Month()-from.Month()) + 1
}
