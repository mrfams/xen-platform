package hr

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func leaveUsedInYear(ctx context.Context, tx pgx.Tx, tid, employeeID, kind string, year int) (int64, error) {
	return leaveInYear(ctx, tx, tid, employeeID, kind, year, "approved")
}

func leavePendingInYear(ctx context.Context, tx pgx.Tx, tid, employeeID, kind string, year int) (int64, error) {
	return leaveInYear(ctx, tx, tid, employeeID, kind, year, "pending")
}

func leaveInYear(ctx context.Context, tx pgx.Tx, tid, employeeID, kind string, year int, status string) (int64, error) {
	rows, err := tx.Query(ctx, `select start_date::text, end_date::text from leave_requests
		where tenant_id=$1 and employee_id=$2::uuid and kind=$3 and status=$4
		and start_date <= make_date($5,12,31) and end_date >= make_date($5,1,1)`,
		tid, employeeID, kind, status, year)
	if err != nil {
		return 0, err
	}
	type span struct{ start, end string }
	var spans []span
	for rows.Next() {
		var s span
		if err := rows.Scan(&s.start, &s.end); err != nil {
			rows.Close()
			return 0, err
		}
		spans = append(spans, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var total int64
	for _, s := range spans {
		d, err := leaveDaysInYear(ctx, tx, tid, employeeID, s.start, s.end, year)
		if err != nil {
			return 0, err
		}
		total += d
	}
	return total, nil
}

// leaveDaysInYear counts leave days in one year. If the employee has published
// shifts in the request range, only those scheduled work dates count. Otherwise
// weekends and public holidays are excluded.
func leaveDaysInYear(ctx context.Context, tx pgx.Tx, tid, employeeID, start, end string, year int) (int64, error) {
	st, _ := time.Parse("2006-01-02", start)
	en, _ := time.Parse("2006-01-02", end)
	if st.IsZero() || en.IsZero() {
		return 0, nil
	}
	yStart := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	yEnd := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
	if st.Before(yStart) {
		st = yStart
	}
	if en.After(yEnd) {
		en = yEnd
	}
	if en.Before(st) {
		return 0, nil
	}
	var shifts int
	_ = tx.QueryRow(ctx, `select count(distinct work_date) from shifts
		where tenant_id=$1 and employee_id=$2::uuid and work_date between $3::date and $4::date`,
		tid, employeeID, st.Format("2006-01-02"), en.Format("2006-01-02")).Scan(&shifts)
	if shifts > 0 {
		return int64(shifts) * 100, nil
	}
	holidays := map[string]bool{}
	rows, err := tx.Query(ctx, `select holiday_date::text, recurring from public_holidays where tenant_id=$1`, tid)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var ds string
		var recurring bool
		if err := rows.Scan(&ds, &recurring); err != nil {
			rows.Close()
			return 0, err
		}
		if t, e := time.Parse("2006-01-02", ds); e == nil {
			if recurring {
				holidays[t.Format("01-02")] = true
			} else {
				holidays[t.Format("2006-01-02")] = true
			}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	var days int64
	for d := st; !d.After(en); d = d.AddDate(0, 0, 1) {
		wd := d.Weekday()
		if wd == time.Saturday || wd == time.Sunday {
			continue
		}
		if holidays[d.Format("2006-01-02")] || holidays[d.Format("01-02")] {
			continue
		}
		days += 100
	}
	return days, nil
}
