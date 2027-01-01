package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

type colInfo struct {
	name        string
	dataType    string
	udtName     string
	nullable    string
	hasDefault  bool
	isIdentity  bool
	isGenerated bool
}

func (e *env) auditDeepTouchTables() error {
	tid, uid, err := e.newOrg("Audit DeepTouch", "GM", "GMD")
	if err != nil {
		return err
	}
	emp, _ := e.createEmployee(tid, uid, 100000)
	_ = emp
	var chatID string
	_ = e.store.Pool.QueryRow(e.ctx, "insert into agent_chats (tenant_id, user_id, title) values ($1::uuid,$2::uuid,'x') returning id::text", tid, uid).Scan(&chatID)
	_ = chatID
	_, _ = e.store.Pool.Exec(e.ctx, "insert into hr_career_paths (tenant_id, name) values ($1::uuid,'x') on conflict do nothing", tid)
	// Parent rows for tables whose foreign keys point at them.
	if emp.ID != "" {
		_ = e.execAs(tid, uid, `insert into hr_onboarding_plans (tenant_id, employee_id, kind) values ($1::uuid,$2::uuid,'onboarding') on conflict do nothing`, tid, emp.ID)
	}
	_ = e.execAs(tid, uid, "insert into tenant_sso (tenant_id) values ($1::uuid) on conflict do nothing", tid)
	_ = e.execAs(tid, uid, "insert into scim_groups (tenant_id, display_name) values ($1::uuid,'deep-touch') on conflict do nothing", tid)
	// An invoice for payments (kind=invoice_payment requires invoice_id).
	_ = e.execAs(tid, uid, `insert into invoices (tenant_id, number, customer_name, issue_date, due_date, status, currency)
		values ($1::uuid,'DT-1','Deep Touch',current_date,current_date,'draft','GMD') on conflict do nothing`, tid)

	rows, err := e.store.Pool.Query(e.ctx, "select table_name from information_schema.tables where table_schema='public' and table_type='BASE TABLE'")
	if err != nil {
		return err
	}
	var tables []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			rows.Close()
			return err
		}
		tables = append(tables, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}

	checkDefs := map[string][]string{}
	for _, t := range tables {
		crows, _ := e.store.Pool.Query(e.ctx,
			"select pg_get_constraintdef(oid) from pg_constraint where conrelid=$1::regclass and contype='c'", t)
		var defs []string
		for crows.Next() {
			var d string
			if err := crows.Scan(&d); err == nil {
				defs = append(defs, d)
			}
		}
		crows.Close()
		checkDefs[t] = defs
	}

	ok, fail, skip := 0, 0, 0
	for _, t := range tables {
		if t == "memberships" {
			skip++
			continue
		}
		if err := e.deepTouchTable(tid, uid, t, checkDefs[t]); err != nil {
			if strings.HasPrefix(err.Error(), "SKIP:") {
				skip++
			} else {
				fail++
				fmt.Printf("  deep-touch FAIL %s: %v\n", t, err)
			}
		} else {
			ok++
		}
	}
	fmt.Printf("  evidence: deep-touched %d/%d tables (fail %d, skip %d)\n", ok, len(tables), fail, skip)
	return nil
}

func (e *env) deepTouchTable(tid, uid, table string, checks []string) error {
	crows, err := e.store.Pool.Query(e.ctx,
		`select column_name, data_type, udt_name, is_nullable,
		        (column_default is not null) as has_default, (is_identity='YES') as is_identity,
		        (is_generated='ALWAYS') as is_generated
		 from information_schema.columns
		 where table_schema='public' and table_name=$1
		 order by ordinal_position`, table)
	if err != nil {
		return err
	}
	var cols []colInfo
	for crows.Next() {
		var c colInfo
		if err := crows.Scan(&c.name, &c.dataType, &c.udtName, &c.nullable, &c.hasDefault, &c.isIdentity, &c.isGenerated); err != nil {
			crows.Close()
			return err
		}
		cols = append(cols, c)
	}
	crows.Close()
	if err := crows.Err(); err != nil {
		return err
	}

	fkMap := map[string][2]string{}
	fkRows, _ := e.store.Pool.Query(e.ctx,
		`select a.attname, rt.relname, ra.attname
		 from pg_constraint c
		 join pg_class t on t.oid = c.conrelid
		 join pg_namespace n on n.oid = t.relnamespace
		 join pg_class rt on rt.oid = c.confrelid
		 join unnest(c.conkey, c.confkey) as k(conkey, confkey) on true
		 join pg_attribute a on a.attrelid = c.conrelid and a.attnum = k.conkey
		 join pg_attribute ra on ra.attrelid = c.confrelid and ra.attnum = k.confkey
		 where c.contype = 'f' and n.nspname = 'public' and t.relname = $1`, table)
	for fkRows.Next() {
		var cn, rt, rc string
		if err := fkRows.Scan(&cn, &rt, &rc); err == nil {
			fkMap[cn] = [2]string{rt, rc}
		}
	}
	fkRows.Close()

	var colNames []string
	var exprs []string
	for _, c := range cols {
		if c.isIdentity || c.hasDefault || c.isGenerated {
			continue
		}
		colNames = append(colNames, `"`+c.name+`"`)
		exprs = append(exprs, e.deepExpr(tid, uid, c, table, fkMap, checks))
	}

	if len(colNames) == 0 {
		tx, err := e.store.Pool.Begin(e.ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(e.ctx)
		if _, err := tx.Exec(e.ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tid, uid); err != nil {
			return err
		}
		_, err = tx.Exec(e.ctx, "select count(*) from "+table)
		if err != nil {
			return err
		}
		return tx.Rollback(e.ctx)
	}

	sql := "insert into " + table + " (" + strings.Join(colNames, ",") + ") values (" + strings.Join(exprs, ",") + ")"

	tx, err := e.store.Pool.Begin(e.ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(e.ctx)
	if _, err := tx.Exec(e.ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tid, uid); err != nil {
		return err
	}
	if _, err := tx.Exec(e.ctx, sql); err != nil {
		return err
	}
	return tx.Rollback(e.ctx)
}

// deepOverrides gives explicit values for columns with multi-column check
// constraints that a per-column heuristic cannot satisfy.
func deepOverrides(table, name string) (string, bool) {
	switch table {
	case "journal_lines":
		switch name {
		case "debit_cents":
			return "1", true
		case "credit_cents":
			return "0", true
		}
	case "payments":
		switch name {
		case "kind":
			return "'invoice_payment'", true
		case "bill_id":
			return "null", true
		}
	case "clock_punches":
		if name == "punch_out" {
			return "null", true
		}
	case "filing_preparations":
		if name == "tax_year" {
			return "2026", true
		}
	}
	return "", false
}

func (e *env) deepExpr(tid, uid string, c colInfo, table string, fkMap map[string][2]string, checks []string) string {
	name := strings.ToLower(c.name)
	if v, ok := deepOverrides(table, name); ok {
		return v
	}
	if name == "tenant_id" || name == "org_id" || name == "organization_id" {
		return fmt.Sprintf("'%s'::uuid", tid)
	}
	if name == "user_id" || name == "created_by" || name == "updated_by" || name == "owner_id" {
		return fmt.Sprintf("'%s'::uuid", uid)
	}

	if ref, ok := fkMap[c.name]; ok {
		var v string
		q := fmt.Sprintf("select %s::text from %s limit 1", ref[1], ref[0])
		_ = e.store.Pool.QueryRow(e.ctx, q).Scan(&v)
		if v != "" {
			if strings.Contains(strings.ToLower(c.dataType), "uuid") {
				return fmt.Sprintf("'%s'::uuid", v)
			}
			return fmt.Sprintf("'%s'", v)
		}
		if c.nullable == "YES" {
			return "null"
		}
	}

	// check constraint literal
	for _, d := range checks {
		if strings.Contains(strings.ToLower(d), strings.ToLower(c.name)) {
			re := regexp.MustCompile(`'[^']*'`)
			m := re.FindString(d)
			if m != "" {
				return m + "::" + c.udtName
			}
		}
	}

	// numeric check constraint fallback: use 1
	isNumeric := strings.Contains(strings.ToLower(c.dataType), "int") ||
		strings.Contains(strings.ToLower(c.dataType), "numeric") ||
		strings.Contains(strings.ToLower(c.dataType), "decimal") ||
		strings.Contains(strings.ToLower(c.dataType), "real") ||
		strings.Contains(strings.ToLower(c.dataType), "double")
	if isNumeric {
		for _, d := range checks {
			if strings.Contains(strings.ToLower(d), strings.ToLower(c.name)) {
				return "1"
			}
		}
	}

	if c.nullable == "YES" && strings.HasSuffix(name, "_id") {
		return "null"
	}

	dt := strings.ToLower(c.dataType)
	udt := strings.ToLower(c.udtName)
	switch {
	case strings.Contains(dt, "uuid"):
		if strings.HasSuffix(name, "_id") {
			return fmt.Sprintf("'%s'::uuid", tid)
		}
		return "gen_random_uuid()"
	case strings.Contains(dt, "boolean"):
		return "false"
	case strings.Contains(dt, "integer") || strings.Contains(dt, "bigint") || strings.Contains(dt, "smallint"):
		return "0"
	case strings.Contains(dt, "numeric") || strings.Contains(dt, "decimal") || strings.Contains(dt, "real") || strings.Contains(dt, "double"):
		return "0"
	case strings.Contains(dt, "timestamp"):
		return "now()"
	case dt == "date":
		return "current_date"
	case dt == "time":
		return "current_time"
	case strings.Contains(dt, "json"):
		return "'{}'::jsonb"
	case strings.Contains(dt, "array") || strings.HasSuffix(udt, "[]"):
		return "'{}'::" + c.udtName
	case dt == "bytea":
		return "'\\x'::bytea"
	case strings.Contains(dt, "character") || strings.Contains(dt, "text") || strings.Contains(dt, "varchar") || strings.Contains(dt, "char"):
		return "''"
	case dt == "USER-DEFINED":
		return e.firstEnumValue(c.udtName)
	default:
		if c.nullable == "YES" {
			return "null"
		}
		return "null"
	}
}

func (e *env) firstEnumValue(enumType string) string {
	var v string
	err := e.store.Pool.QueryRow(e.ctx,
		"select enumlabel from pg_enum where enumtypid = (select oid from pg_type where typname=$1) order by enumsortorder limit 1", enumType).Scan(&v)
	if err != nil || v == "" {
		return "null"
	}
	return fmt.Sprintf("'%s'::%s", v, enumType)
}

var _ = pgx.Tx(nil)
