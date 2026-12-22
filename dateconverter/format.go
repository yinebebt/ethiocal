package dateconverter

import (
	"fmt"
	"time"
)

// Amharic month names (1-based index).
var ethMonthNames = [13]string{
	"መስከረም", "ጥቅምት", "ኅዳር", "ታኅሣሥ", "ጥር", "የካቲት",
	"መጋቢት", "ሚያዝያ", "ግንቦት", "ሰኔ", "ሐምሌ", "ነሐሴ", "ጳጉሜ",
}

// Amharic weekday names indexed by time.Weekday (Sunday = 0).
var ethWeekdayNames = [7]string{
	"እሁድ", "ሰኞ", "ማክሰኞ", "ረቡዕ", "ሐሙስ", "አርብ", "ቅዳሜ",
}

// FormatGregorian returns a long English Gregorian date with weekday.
// e.g. "Monday, July 2, 2012".
func FormatGregorian(t time.Time) string {
	return t.Format("Monday, January 2, 2006")
}

// FormatGregorianDate is FormatGregorian for a date as GregorianDate gives
// it: Julian before 15 Oct 1582, Gregorian after. time.Date uses Gregorian
// rules only, so it would turn Julian 1500-02-29 into March 1 and give Julian
// dates the wrong weekday.
func FormatGregorianDate(year, month, day int) string {
	if year > 1582 || (year == 1582 && (month > 10 || (month == 10 && day >= 15))) {
		return FormatGregorian(time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC))
	}
	// Julian day number of a Julian calendar date; JDN + 1 mod 7 is the weekday.
	a := (14 - month) / 12
	y := year + 4800 - a
	m := month + 12*a - 3
	jdn := day + (153*m+2)/5 + 365*y + y/4 - 32083
	return fmt.Sprintf("%s, %s %d, %d", time.Weekday((jdn+1)%7), time.Month(month), day, year)
}

// FormatEthiopian returns an Amharic long form with weekday.
// e.g. "መስከረም 5፣ 2017 (እሁድ)".
func FormatEthiopian(year, month, day int) (string, error) {
	if !isValidEthiopian(year, month, day) {
		return "", fmt.Errorf("not a valid Ethiopian date")
	}
	return fmt.Sprintf("%s %d፣ %d (%s)", ethMonthNames[month-1], day, year, ethWeekdayNames[Weekday(year, month, day)]), nil
}

// Weekday returns the weekday of an Ethiopian date. It counts from the
// Ethiopian date itself: the time.Time from Gregorian holds a Julian date
// before 1582, and Go reads it as a Gregorian date, so its Weekday is wrong
// there.
func Weekday(year, month, day int) time.Weekday {
	// Julian day number; Meskerem 1, 1 E.C. is JDN 1724221.
	jdn := 1724220 + 365*(year-1) + year/4 + 30*(month-1) + day
	return time.Weekday((jdn + 1) % 7)
}
