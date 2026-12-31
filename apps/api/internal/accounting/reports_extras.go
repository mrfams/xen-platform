package accounting

import (
	"context"
	"encoding/csv"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ShiftYears moves a date range by whole years (used for prior-year
// comparatives). Pure and tested. Leap-day end dates clamp to the month end.
func ShiftYears(from, to string, years int) (string, string, error) {
	shift := func(s string) (string, error) {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
		if err != nil {
			return "", httpx.BadRequest("dates must look like 2026-01-31")
		}
		y, m, d := t.Date()
		ny := y + years
		// Clamp day to the last day of the target month (Feb 29 -> Feb 28).
		last := time.Date(ny, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
		if d > last {
			d = last
		}
		return time.Date(ny, m, d, 0, 0, 0, 0, time.UTC).Format("2006-01-02"), nil
	}
	f, err := shift(from)
	if err != nil {
		return "", "", err
	}
	t, err := shift(to)
	if err != nil {
		return "", "", err
	}
	return f, t, nil
}

// MonthEnds returns the last day of each month of one year as YYYY-MM-DD.
func MonthEnds(year int) []string {
	out := make([]string, 0, 12)
	for m := time.January; m <= time.December; m++ {
		d := time.Date(year, m+1, 0, 0, 0, 0, 0, time.UTC)
		out = append(out, d.Format("2006-01-02"))
	}
	return out
}

// TrialBalanceMonthly returns the cumulative trial balance at each month end
// of a calendar year (12 columns per account) for the monthly export.
func (s *Service) TrialBalanceMonthly(ctx context.Context, year int, entityCode, ccCode, projectCode string) ([]map[string]any, error) {
	if year < 2000 || year > 2100 {
		return nil, httpx.BadRequest("year must be between 2000 and 2100")
	}
	type key struct{ code, name, typ string }
	order := []key{}
	byKey := map[key]map[string][2]int64{}
	for _, asOf := range MonthEnds(year) {
		rows, _, _, err := s.TrialBalanceFiltered(ctx, asOf, entityCode, ccCode, projectCode)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			k := key{r.Code, r.Name, r.Type}
			if _, ok := byKey[k]; !ok {
				byKey[k] = map[string][2]int64{}
				order = append(order, k)
			}
			byKey[k][asOf] = [2]int64{r.Debit, r.Credit}
		}
	}
	out := make([]map[string]any, 0, len(order))
	for _, k := range order {
		row := map[string]any{"account_code": k.code, "account_name": k.name, "account_type": k.typ, "months": byKey[k]}
		out = append(out, row)
	}
	return out, nil
}

// TrialBalanceMonthlyCSV writes one row per account per month:
// account_code,account_name,account_type,month_end,debit_cents,credit_cents,balance_cents
func (s *Service) TrialBalanceMonthlyCSV(ctx context.Context, year int, entityCode, ccCode, projectCode string) ([]byte, error) {
	rows, err := s.TrialBalanceMonthly(ctx, year, entityCode, ccCode, projectCode)
	if err != nil {
		return nil, err
	}
	months := MonthEnds(year)
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"account_code", "account_name", "account_type", "month_end", "debit_cents", "credit_cents", "balance_cents"})
	for _, row := range rows {
		monthsMap := row["months"].(map[string][2]int64)
		for _, m := range months {
			dc := monthsMap[m]
			_ = w.Write([]string{
				csvCell(row["account_code"].(string)), csvCell(row["account_name"].(string)), csvCell(row["account_type"].(string)),
				m, strconv.FormatInt(dc[0], 10), strconv.FormatInt(dc[1], 10), strconv.FormatInt(dc[0]-dc[1], 10),
			})
		}
	}
	w.Flush()
	return []byte(b.String()), w.Error()
}

func csvCell(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return ' '
		}
		return r
	}, s)
	// Stop spreadsheet formula injection.
	if s != "" && strings.ContainsRune("=+-@", rune(s[0])) {
		return "'" + s
	}
	return s
}

// ListCalendars returns fiscal calendars with their periods.
func (s *Service) ListCalendars(ctx context.Context) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id::text, coalesce(entity_code,''), name, year_start_month, year_start_day, created_at::text from fiscal_calendars where tenant_id=$1 order by name`, tid)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, entity, name, created string
			var sm, sd int
			if err := rows.Scan(&id, &entity, &name, &sm, &sd, &created); err != nil {
				return err
			}
			out = append(out, map[string]any{
				"id": id, "entity_code": entity, "name": name,
				"year_start_month": sm, "year_start_day": sd, "created_at": created,
			})
		}
		return rows.Err()
	})
	return out, err
}

// UpdateCalendar changes a calendar's name or start date. Periods already
// generated keep their dates; regenerate after a change to apply it.
func (s *Service) UpdateCalendar(ctx context.Context, id string, in CalendarInput) error {
	if strings.TrimSpace(in.Name) == "" {
		return httpx.BadRequest("name required")
	}
	if in.StartMonth < 1 || in.StartMonth > 12 {
		return httpx.BadRequest("year_start_month must be 1 to 12")
	}
	if in.StartDay < 1 || in.StartDay > 28 {
		return httpx.BadRequest("year_start_day must be 1 to 28")
	}
	tid := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `update fiscal_calendars set name=$3, year_start_month=$4, year_start_day=$5 where id=$1 and tenant_id=$2`,
			id, tid, strings.TrimSpace(in.Name), in.StartMonth, in.StartDay)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate") {
				return httpx.Conflict("a calendar with this name already exists for the entity")
			}
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.NotFound("fiscal calendar not found")
		}
		return audit.Write(ctx, tx, tid, "fiscal_calendar.update", "fiscal_calendar", id, nil,
			map[string]any{"name": in.Name, "year_start_month": in.StartMonth, "year_start_day": in.StartDay})
	})
}

// ListFiscalPeriods returns the periods of one calendar.
func (s *Service) ListFiscalPeriods(ctx context.Context, calendarID string) ([]map[string]any, error) {
	tid := httpx.TenantID(ctx)
	out := []map[string]any{}
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select id::text, label, period_number, is_year_end, start_date::text, end_date::text, status
			from fiscal_periods where tenant_id=$1 and calendar_id=$2 order by start_date`, tid, calendarID)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id, label, start, end, status string
			var num int
			var ye bool
			if err := rows.Scan(&id, &label, &num, &ye, &start, &end, &status); err != nil {
				return err
			}
			out = append(out, map[string]any{"id": id, "label": label, "period_number": num, "is_year_end": ye, "start_date": start, "end_date": end, "status": status})
		}
		return rows.Err()
	})
	return out, err
}
