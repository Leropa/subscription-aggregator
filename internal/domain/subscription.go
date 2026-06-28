package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("subscription not found")

type CustomMonthYear time.Time

func (c *CustomMonthYear) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), "\"")
	if s == "null" || s == "" {
		return nil
	}
	t, err := time.Parse("01-2006", s)
	if err != nil {
		return err
	}
	*c = CustomMonthYear(t)
	return nil
}

func (c CustomMonthYear) MarshalJSON() ([]byte, error) {
	t := time.Time(c)
	if t.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + t.Format("01-2006") + `"`), nil
}

func (c CustomMonthYear) Time() time.Time {
	return time.Time(c)
}

type Subscription struct {
	ID          uuid.UUID        `json:"id"`
	ServiceName string           `json:"service_name"`
	Price       int              `json:"price"`
	UserID      uuid.UUID        `json:"user_id"`
	StartDate   CustomMonthYear  `json:"start_date"`
	EndDate     *CustomMonthYear `json:"end_date,omitempty"`
}

type Filter struct {
	UserID      *uuid.UUID
	ServiceName *string
	StartDate   time.Time
	EndDate     time.Time
}
