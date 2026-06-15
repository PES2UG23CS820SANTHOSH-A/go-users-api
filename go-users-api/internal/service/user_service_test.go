package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	now := time.Now().UTC()

	tests := []struct {
		name string
		dob  time.Time
		want int
	}{
		{
			name: "born exactly 30 years ago today",
			dob:  now.AddDate(-30, 0, 0),
			want: 30,
		},
		{
			name: "birthday is tomorrow – should be one year less",
			dob:  time.Date(now.Year()-25, now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC),
			want: 24,
		},
		{
			name: "birthday was yesterday – full year counted",
			dob:  time.Date(now.Year()-25, now.Month(), now.Day()-1, 0, 0, 0, 0, time.UTC),
			want: 25,
		},
		{
			name: "newborn (dob = today) – age is 0",
			dob:  now,
			want: 0,
		},
		{
			name: "born in 1990-05-10 (Alice example)",
			dob:  time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			want: expectedAge(time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC)),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateAge(tc.dob)
			if got != tc.want {
				t.Errorf("CalculateAge(%v) = %d; want %d", tc.dob, got, tc.want)
			}
		})
	}
}

// expectedAge mirrors CalculateAge logic so tests remain time-agnostic.
func expectedAge(dob time.Time) int {
	now := time.Now().UTC()
	years := now.Year() - dob.Year()
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}
	if years < 0 {
		return 0
	}
	return years
}
