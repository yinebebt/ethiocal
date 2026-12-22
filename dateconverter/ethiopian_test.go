package dateconverter

import (
	"testing"
	"time"
)

func TestConvert(t *testing.T) {
	t.Parallel()

	pairs := []struct{ gy, gm, gd, ey, em, ed int }{
		{2022, 9, 28, 2015, 1, 18},
		{2022, 9, 11, 2015, 1, 1},
		{2025, 2, 2, 2017, 5, 25},
		{1582, 10, 4, 1575, 2, 7},
		{1582, 10, 15, 1575, 2, 8},
	}
	for _, tt := range pairs {
		g := time.Date(tt.gy, time.Month(tt.gm), tt.gd, 0, 0, 0, 0, time.UTC)
		e := time.Date(tt.ey, time.Month(tt.em), tt.ed, 0, 0, 0, 0, time.UTC)
		t.Run(g.Format("2006-01-02"), func(t *testing.T) {
			got, err := Ethiopian(tt.gy, tt.gm, tt.gd)
			if err != nil {
				t.Fatal(err)
			}
			if !got.Equal(e) {
				t.Errorf("Ethiopian: got %v, want %v", got, e)
			}

			got, err = Gregorian(tt.ey, tt.em, tt.ed)
			if err != nil {
				t.Fatal(err)
			}
			if !got.Equal(g) {
				t.Errorf("Gregorian: got %v, want %v", got, g)
			}
		})
	}
}

func TestGregorian_pagume(t *testing.T) {
	t.Parallel()

	got, err := Gregorian(2015, 13, 6)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(time.Date(2023, 9, 11, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("leap pagume 6: got %v", got)
	}

	got, err = Gregorian(2016, 13, 5)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(time.Date(2024, 9, 10, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("non-leap pagume 5: got %v", got)
	}
}

func TestEthiopian_leapDay(t *testing.T) {
	t.Parallel()
	got, err := Ethiopian(2024, 2, 29)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(time.Date(2016, 6, 21, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("got %v, want 2016-06-21", got)
	}
}

func TestInvalid(t *testing.T) {
	t.Parallel()
	if _, err := Ethiopian(0, 1, 1); err == nil {
		t.Error("year 0")
	}
	if _, err := Ethiopian(1582, 10, 10); err == nil {
		t.Error("reform gap")
	}
	if _, err := Gregorian(2015, 13, 7); err == nil {
		t.Error("pagume 7")
	}
	if _, err := Gregorian(2016, 13, 6); err == nil {
		t.Error("pagume 6 non-leap")
	}
	if _, _, _, err := EthiopianDate(7, 1, 1); err == nil {
		t.Error("before Ethiopian year 1")
	}
}

func TestGregorian_yearsDivisibleByFour(t *testing.T) {
	t.Parallel()

	pairs := []struct{ ey, em, ed, gy, gm, gd int }{
		{2016, 1, 1, 2023, 9, 12},
		{2016, 9, 14, 2024, 5, 22},
		{2020, 1, 1, 2027, 9, 12},
		{1992, 1, 1, 1999, 9, 12},
		// century years: the Julian-Gregorian gap grows after February 1900 and 2100
		{1892, 1, 1, 1899, 9, 11},
		{1893, 1, 1, 1900, 9, 11},
		{2093, 1, 1, 2100, 9, 12},
	}
	for _, tt := range pairs {
		got, err := Gregorian(tt.ey, tt.em, tt.ed)
		if err != nil {
			t.Fatal(err)
		}
		if want := time.Date(tt.gy, time.Month(tt.gm), tt.gd, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
			t.Errorf("Gregorian(%d, %d, %d): got %v, want %v", tt.ey, tt.em, tt.ed, got.Format("2006-01-02"), want.Format("2006-01-02"))
		}
	}

	got, err := Ethiopian(1901, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(1893, 4, 23, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("Ethiopian(1901, 1, 1): got %v, want %v", got.Format("2006-01-02"), want.Format("2006-01-02"))
	}
}

func TestGregorian_consecutiveDays(t *testing.T) {
	t.Parallel()

	// The last day of each Ethiopian year must be followed by Meskerem 1 of the next.
	for year := 1600; year <= 2400; year++ {
		pagume := 5
		if year%4 == 3 {
			pagume = 6
		}
		last, err := Gregorian(year, 13, pagume)
		if err != nil {
			t.Fatal(err)
		}
		first, err := Gregorian(year+1, 1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if !first.Equal(last.AddDate(0, 0, 1)) {
			t.Errorf("Pagume %d, %d = %v but Meskerem 1, %d = %v", pagume, year, last.Format("2006-01-02"), year+1, first.Format("2006-01-02"))
		}
	}
}

func TestGregorian_julianYearsDivisibleByFour(t *testing.T) {
	t.Parallel()

	// Before 1582 the result is a Julian date. After an Ethiopian leap year,
	// Meskerem 1 falls on August 30 instead of August 29.
	pairs := []struct{ ey, em, ed, gy, gm, gd int }{
		{4, 1, 1, 11, 8, 30},
		{1500, 1, 1, 1507, 8, 30},
		{1572, 1, 1, 1579, 8, 30},
		{1572, 2, 7, 1579, 10, 5},
		{1571, 1, 1, 1578, 8, 29},
		{1573, 1, 1, 1580, 8, 29},
	}
	for _, tt := range pairs {
		got, err := Gregorian(tt.ey, tt.em, tt.ed)
		if err != nil {
			t.Fatal(err)
		}
		if want := time.Date(tt.gy, time.Month(tt.gm), tt.gd, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
			t.Errorf("Gregorian(%d, %d, %d): got %v, want %v", tt.ey, tt.em, tt.ed, got.Format("2006-01-02"), want.Format("2006-01-02"))
		}
	}
}

func TestEthiopian_julian(t *testing.T) {
	t.Parallel()

	// Before 15 Oct 1582 the input is a Julian date. Genna (Tahsas 29) is
	// December 25, so January 1 is Tir 6, or Tir 5 after an Ethiopian leap year.
	pairs := []struct{ gy, gm, gd, ey, em, ed int }{
		{1581, 1, 1, 1573, 5, 6},
		{1580, 1, 1, 1572, 5, 5},
		{1581, 1, 25, 1573, 5, 30},
		{1581, 1, 26, 1573, 6, 1},
		{1581, 12, 25, 1574, 4, 29},
		{1581, 12, 27, 1574, 5, 1},
		{1581, 12, 31, 1574, 5, 5},
		// Julian century years are leap years.
		{1500, 1, 1, 1492, 5, 5},
		{1500, 2, 29, 1492, 7, 4},
		{1500, 3, 1, 1492, 7, 5},
		{1500, 12, 31, 1493, 5, 5},
		// 1582 before the reform is Julian too.
		{1582, 1, 1, 1574, 5, 6},
		{1582, 9, 30, 1575, 2, 3},
	}
	for _, tt := range pairs {
		got, err := Ethiopian(tt.gy, tt.gm, tt.gd)
		if err != nil {
			t.Errorf("Ethiopian(%d, %d, %d): %v", tt.gy, tt.gm, tt.gd, err)
			continue
		}
		if want := time.Date(tt.ey, time.Month(tt.em), tt.ed, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
			t.Errorf("Ethiopian(%d, %d, %d): got %v, want %v", tt.gy, tt.gm, tt.gd, got.Format("2006-01-02"), want.Format("2006-01-02"))
		}
	}
}

func TestEthiopianDate_pagumeAndTikimt(t *testing.T) {
	t.Parallel()

	// A time.Time cannot hold Pagume (month 13), Tikimt 30, or Tikimt 29 in
	// most years, so these days only work through EthiopianDate.
	pairs := []struct{ gy, gm, gd, ey, em, ed int }{
		{2024, 9, 6, 2016, 13, 1},
		{2024, 9, 10, 2016, 13, 5},
		{2023, 9, 11, 2015, 13, 6},
		{2024, 11, 8, 2017, 2, 29},
		{2024, 11, 9, 2017, 2, 30},
		{2025, 11, 8, 2018, 2, 29},
		{2025, 2, 2, 2017, 5, 25},
	}
	for _, tt := range pairs {
		ey, em, ed, err := EthiopianDate(tt.gy, tt.gm, tt.gd)
		if err != nil {
			t.Errorf("EthiopianDate(%d, %d, %d): %v", tt.gy, tt.gm, tt.gd, err)
			continue
		}
		if ey != tt.ey || em != tt.em || ed != tt.ed {
			t.Errorf("EthiopianDate(%d, %d, %d): got %d-%d-%d, want %d-%d-%d", tt.gy, tt.gm, tt.gd, ey, em, ed, tt.ey, tt.em, tt.ed)
		}
	}
}

func TestEthiopianDate_roundTrip(t *testing.T) {
	t.Parallel()

	// Every day must come back as the same day through Gregorian.
	for day := time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC); day.Year() <= 2100; day = day.AddDate(0, 0, 1) {
		ey, em, ed, err := EthiopianDate(day.Year(), int(day.Month()), day.Day())
		if err != nil {
			t.Errorf("EthiopianDate(%s): %v", day.Format("2006-01-02"), err)
			continue
		}
		got, err := Gregorian(ey, em, ed)
		if err != nil {
			t.Errorf("Gregorian(%d, %d, %d) from %s: %v", ey, em, ed, day.Format("2006-01-02"), err)
			continue
		}
		if !got.Equal(day) {
			t.Errorf("EthiopianDate(%s) = %d-%d-%d, but Gregorian gives %s", day.Format("2006-01-02"), ey, em, ed, got.Format("2006-01-02"))
		}
	}
}

func TestGregorian_julianWholeYear(t *testing.T) {
	t.Parallel()

	// Before Tikimt 8, 1575 (15 Oct 1582) the whole Ethiopian year is a
	// Julian date, not only Meskerem 1 to Tikimt 7.
	pairs := []struct{ ey, em, ed, gy, gm, gd int }{
		{1573, 2, 7, 1580, 10, 4},
		{1573, 2, 8, 1580, 10, 5},
		{1573, 5, 6, 1581, 1, 1},
		{1574, 13, 5, 1582, 8, 28},
		{1492, 7, 5, 1500, 3, 1},
		{1, 13, 5, 9, 8, 28},
	}
	for _, tt := range pairs {
		got, err := Gregorian(tt.ey, tt.em, tt.ed)
		if err != nil {
			t.Errorf("Gregorian(%d, %d, %d): %v", tt.ey, tt.em, tt.ed, err)
			continue
		}
		if want := time.Date(tt.gy, time.Month(tt.gm), tt.gd, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
			t.Errorf("Gregorian(%d, %d, %d): got %v, want %v", tt.ey, tt.em, tt.ed, got.Format("2006-01-02"), want.Format("2006-01-02"))
		}
	}
}

func TestGregorian_julianRoundTrip(t *testing.T) {
	t.Parallel()

	// Gregorian must undo EthiopianDate for every Julian day up to the reform.
	monthDays := []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	for y := 1501; y <= 1582; y++ {
		for m := 1; m <= 12; m++ {
			days := monthDays[m]
			if m == 2 && y%4 == 0 {
				days = 29
			}
			for d := 1; d <= days; d++ {
				if y == 1582 && (m > 10 || (m == 10 && d > 4)) {
					return
				}
				ey, em, ed, err := EthiopianDate(y, m, d)
				if err != nil {
					t.Errorf("EthiopianDate(%04d-%02d-%02d): %v", y, m, d, err)
					continue
				}
				got, err := Gregorian(ey, em, ed)
				if err != nil {
					t.Errorf("Gregorian(%d, %d, %d) from Julian %04d-%02d-%02d: %v", ey, em, ed, y, m, d, err)
					continue
				}
				if got.Year() != y || int(got.Month()) != m || got.Day() != d {
					t.Errorf("EthiopianDate(%04d-%02d-%02d) = %d-%d-%d, but Gregorian gives %s", y, m, d, ey, em, ed, got.Format("2006-01-02"))
				}
			}
		}
	}
}

func TestGregorianDate_julianCenturyLeapDay(t *testing.T) {
	t.Parallel()

	// Julian 1500 is a leap year: Megabit 4, 1492 is 1500-02-29, which a
	// time.Time cannot hold.
	gy, gm, gd, err := GregorianDate(1492, 7, 4)
	if err != nil {
		t.Fatalf("GregorianDate(1492, 7, 4): %v", err)
	}
	if gy != 1500 || gm != 2 || gd != 29 {
		t.Errorf("GregorianDate(1492, 7, 4) = %d-%d-%d, want 1500-2-29", gy, gm, gd)
	}
}

func TestGregorianDate_julianRoundTrip(t *testing.T) {
	t.Parallel()

	// GregorianDate must undo EthiopianDate for every Julian day, century
	// leap days too.
	monthDays := []int{0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31}
	for y := 9; y <= 1582; y++ {
		for m := 1; m <= 12; m++ {
			days := monthDays[m]
			if m == 2 && y%4 == 0 {
				days = 29
			}
			for d := 1; d <= days; d++ {
				if y == 1582 && (m > 10 || (m == 10 && d > 4)) {
					return
				}
				ey, em, ed, err := EthiopianDate(y, m, d)
				if err != nil {
					t.Errorf("EthiopianDate(%04d-%02d-%02d): %v", y, m, d, err)
					continue
				}
				gy, gm, gd, err := GregorianDate(ey, em, ed)
				if err != nil {
					t.Errorf("GregorianDate(%d, %d, %d) from Julian %04d-%02d-%02d: %v", ey, em, ed, y, m, d, err)
					continue
				}
				if gy != y || gm != m || gd != d {
					t.Errorf("EthiopianDate(%04d-%02d-%02d) = %d-%d-%d, but GregorianDate gives %04d-%02d-%02d", y, m, d, ey, em, ed, gy, gm, gd)
				}
			}
		}
	}
}
