package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
)

type colInfo struct {
	name       string
	dataType   string
	udtName    string
	nullable  string
	hasDefault bool
	isIdentity bool
}

func (e *env) auditDeepTouchTables() error {
	tid, uid, err := e.newOrg("Audit DeepTouch", "GM", "GMD")
	if err != nil {
		return err
	}
	// seed an employee so FKs to employees can resolve
	emp, _ := e.createEmployee(tid, uid, 100000)
	_ = emp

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

	// check constraints per table: table -> []def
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
		        (column_default is not null) as has_default, (is_identity='YES') as is_identity
		 from information_schema.columns
		 where table_schema='public' and table_name=$1
		 order by ordinal_position`, table)
	if err != nil {
		return err
	}
	var cols []colInfo
	for crows.Next() {
		var c colInfo
		if err := crows.Scan(&c.name, &c.dataType, &c.udtName, &c.nullable, &c.hasDefault, &c.isIdentity); err != nil {
			crows.Close()
			return err
		}
		cols = append(cols, c)
	}
	crows.Close()
	if err := crows.Err(); err != nil {
		return err
	}

	// FK resolution map: column -> (refTable, refCol)
	fkMap := map[string][2]string{}
	fkRows, _ := e.store.Pool.Query(e.ctx,
		`select kcu.column_name, ccu.table_name, ccu.column_name
		 from information_schema.table_constraints tc
		 join information_schema.key_column_usage kcu on kcu.constraint_name=tc.constraint_name and kcu.table_schema=tc.table_schema
		 join information_schema.constraint_column_usage ccu on ccu.constraint_name=tc.constraint_name and ccu.table_schema=tc.table_schema
		 where tc.constraint_type='FOREIGN KEY' and tc.table_schema='public' and tc.table_name=$1`, table)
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
		if c.isIdentity || c.hasDefault {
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

func (e *env) deepExpr(tid, uid string, c colInfo, table string, fkMap map[string][2]string, checks []string) string {
	name := strings.ToLower(c.name)
	if name == "tenant_id" || name == "org_id" || name == "organization_id" {
		return fmt.Sprintf("'%s'::uuid", tid)
	}
	if name == "user_id" || name == "created_by" || name == "updated_by" || name == "owner_id" {
		return fmt.Sprintf("'%s'::uuid", uid)
	}

	// FK resolution
	if ref, ok := fkMap[c.name]; ok {
		// try to get an existing value from referenced table
		var v string
		q := fmt.Sprintf("select %s::text from %s limit 1", ref[1], ref[0])
		_ = e.store.Pool.QueryRow(e.ctx, q).Scan(&v)
		if v != "" {
			return fmt.Sprintf("'%s'::%s", v, fkCastType(c))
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

func fkCastType(c colInfo) string {
	if strings.Contains(strings.ToLower(c.dataType), "uuid") {
		return "uuid"
	}
	return c.udtName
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
