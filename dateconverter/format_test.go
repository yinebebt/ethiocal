package dateconverter

import (
	"testing"
	"time"
)

func TestFormatGregorian(t *testing.T) {
	d := time.Date(2012, time.July, 2, 0, 0, 0, 0, time.UTC)
	got := FormatGregorian(d)
	want := "Monday, July 2, 2012"
	if got != want {
		t.Errorf("FormatGregorian: got %q want %q", got, want)
	}
}

func TestFormatEthiopian(t *testing.T) {
	// 2015-01-18 E.C. == 2022-09-28 G.C. (Wednesday)
	got, err := FormatEthiopian(2015, 1, 18)
	if err != nil {
		t.Fatalf("FormatEthiopian: %v", err)
	}
	want := "መስከረም 18፣ 2015 (ረቡዕ)"
	if got != want {
		t.Errorf("FormatEthiopian: got %q want %q", got, want)
	}

	et, err := Ethiopian(2022, 9, 28)
	if err != nil {
		t.Fatalf("Ethiopian: %v", err)
	}
	got, err = FormatEthiopian(et.Year(), int(et.Month()), et.Day())
	if err != nil {
		t.Fatalf("FormatEthiopian from conversion: %v", err)
	}
	if got != want {
		t.Errorf("FormatEthiopian from conversion: got %q want %q", got, want)
	}
}

func TestFormatEthiopian_julianWeekday(t *testing.T) {
	// Meskerem 10, 1573 is Julian 7 Sep 1580, a Wednesday.
	got, err := FormatEthiopian(1573, 1, 10)
	if err != nil {
		t.Fatalf("FormatEthiopian: %v", err)
	}
	want := "መስከረም 10፣ 1573 (ረቡዕ)"
	if got != want {
		t.Errorf("FormatEthiopian: got %q want %q", got, want)
	}
}

func TestFormatGregorianDate(t *testing.T) {
	tests := []struct {
		y, m, d int
		want    string
	}{
		// Julian dates: century years are leap years.
		{1500, 2, 29, "Saturday, February 29, 1500"},
		{1500, 3, 1, "Sunday, March 1, 1500"},
		{1580, 12, 27, "Tuesday, December 27, 1580"},
		{1581, 1, 1, "Sunday, January 1, 1581"},
		// The last Julian day and the first Gregorian day.
		{1582, 10, 4, "Thursday, October 4, 1582"},
		{1582, 10, 15, "Friday, October 15, 1582"},
		{2025, 2, 1, "Saturday, February 1, 2025"},
	}
	for _, tt := range tests {
		if got := FormatGregorianDate(tt.y, tt.m, tt.d); got != tt.want {
			t.Errorf("FormatGregorianDate(%d, %d, %d) = %q, want %q", tt.y, tt.m, tt.d, got, tt.want)
		}
	}
}

func TestWeekday(t *testing.T) {
	// Tir 1, 1573 is Julian 27 Dec 1580, a Tuesday.
	if got := Weekday(1573, 5, 1); got != time.Tuesday {
		t.Errorf("Weekday(1573, 5, 1) = %v, want Tuesday", got)
	}
	// After the reform the time.Time from Gregorian has the right weekday.
	for y := 1576; y <= 2100; y++ {
		for m := 1; m <= 13; m++ {
			days := 30
			if m == 13 {
				days = 5
				if y%4 == 3 {
					days = 6
				}
			}
			for d := 1; d <= days; d++ {
				g, err := Gregorian(y, m, d)
				if err != nil {
					t.Fatalf("Gregorian(%d, %d, %d): %v", y, m, d, err)
				}
				if got := Weekday(y, m, d); got != g.Weekday() {
					t.Fatalf("Weekday(%d, %d, %d) = %v, want %v", y, m, d, got, g.Weekday())
				}
			}
		}
	}
}
