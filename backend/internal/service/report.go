package service

import (
	"database/sql"
	"errors"
	"time"

	"panda-land/internal/store"
)

var ErrBadDate = errors.New("bad_date")

// DayReport is the summary of one day of the ledger.
type DayReport struct {
	Date        string // "YYYY-MM-DD"
	MoneyTotal  int64
	MoneyByType map[string]int64 // only types with money
	PointsSpent map[string]int64 // machine, zone, cinema, extension, as positive numbers
	BonusGiven  int64
	ByStaff     []store.StaffTotal
	Rows        int64
}

// DayReportFor builds the report of one day ("YYYY-MM-DD", or "" for today in Casablanca).
func DayReportFor(conn *sql.DB, date string, now time.Time) (DayReport, error) {
	if date == "" {
		date = now.In(casablanca).Format("2006-01-02")
	}
	start, end, err := dayRange(date)
	if err != nil {
		return DayReport{}, ErrBadDate
	}
	from := start.UTC().Format(sqliteTimeFormat)
	to := end.UTC().Format(sqliteTimeFormat)

	byType, err := store.TotalsByType(conn, from, to)
	if err != nil {
		return DayReport{}, err
	}
	byStaff, err := store.TotalsByStaff(conn, from, to)
	if err != nil {
		return DayReport{}, err
	}

	report := sumByType(byType)
	report.Date = date
	report.ByStaff = byStaff
	return report, nil
}

// dayRange turns "2026-12-10" into the start and end of that day in Casablanca time
// (00:00 to the next day's 00:00). The ledger is in UTC, so the caller converts.
// It uses no database, so it is easy to test.
func dayRange(date string) (start, end time.Time, err error) {
	start, err = time.ParseInLocation("2006-01-02", date, casablanca)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	return start, start.AddDate(0, 0, 1), nil
}

// sumByType turns the totals per ledger type into the report numbers.
func sumByType(totals []store.TypeTotal) DayReport {
	report := DayReport{MoneyByType: map[string]int64{}, PointsSpent: map[string]int64{}}
	for _, t := range totals {
		report.Rows += t.Rows
		report.MoneyTotal += t.Money
		if t.Money != 0 {
			report.MoneyByType[t.Type] = t.Money
		}
		switch t.Type {
		case "machine", "zone", "cinema", "extension":
			report.PointsSpent[t.Type] = -t.Points // these rows are negative
		case "bonus":
			report.BonusGiven = t.Points
		}
	}
	return report
}
