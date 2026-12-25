package main

import (
	"fmt"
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

	ok, fail := 0, 0
	for _, t := range tables {
		if err := e.deepTouchTable(tid, uid, t); err != nil {
			fail++
			fmt.Printf("  deep-touch FAIL %s: %v\n", t, err)
		} else {
			ok++
		}
	}
	fmt.Printf("  evidence: deep-touched %d/%d tables (fail %d)\n", ok, len(tables), fail)
	return nil
}

func (e *env) deepTouchTable(tid, uid, table string) error {
	// introspect columns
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

	// primary key columns
	pkRows, err := e.store.Pool.Query(e.ctx,
		`select kcu.column_name
		 from information_schema.table_constraints tc
		 join information_schema.key_column_usage kcu on kcu.constraint_name=tc.constraint_name and kcu.table_schema=tc.table_schema
		 where tc.table_schema='public' and tc.table_name=$1 and tc.constraint_type='PRIMARY KEY'`, table)
	if err != nil {
		return err
	}
	pkSet := map[string]bool{}
	for pkRows.Next() {
		var cn string
		if err := pkRows.Scan(&cn); err != nil {
			pkRows.Close()
			return err
		}
		pkSet[cn] = true
	}
	pkRows.Close()

	// build insert
	var colNames []string
	var exprs []string
	for _, c := range cols {
		if c.isIdentity {
			continue
		}
		if c.hasDefault {
			continue
		}
		// skip columns that are likely FKs we can't satisfy? keep; nullable ones -> null
		colNames = append(colNames, `"`+c.name+`"`)
		exprs = append(exprs, e.deepExpr(tid, uid, c, pkSet[c.name], table))
	}

	if len(colNames) == 0 {
		// no insertable columns; just do a select
		tx, err := e.store.Pool.Begin(e.ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(e.ctx)
		if _, err := tx.Exec(e.ctx, "select set_config('app.tenant_id', $1, true), set_config('app.user_id', $2, true)", tid, uid); err != nil {
			return err
		}
		_, err = tx.Exec(e.ctx, "select count(*) from "+table)
		return err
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
	// rollback to avoid persisting data
	return tx.Rollback(e.ctx)
}

func (e *env) deepExpr(tid, uid string, c colInfo, isPK bool, table string) string {
	name := strings.ToLower(c.name)
	// org/tenant/user columns
	if name == "tenant_id" || name == "org_id" || name == "organization_id" {
		return fmt.Sprintf("'%s'::uuid", tid)
	}
	if name == "user_id" || name == "created_by" || name == "updated_by" || name == "owner_id" {
		return fmt.Sprintf("'%s'::uuid", uid)
	}
	if c.nullable == "YES" {
		// for nullable FK-ish columns, use null to avoid FK failures
		if strings.HasSuffix(name, "_id") {
			return "null"
		}
	}
	dt := strings.ToLower(c.dataType)
	udt := strings.ToLower(c.udtName)
	switch {
	case strings.Contains(dt, "uuid"):
		if isPK {
			return "gen_random_uuid()"
		}
		if strings.HasSuffix(name, "_id") {
			// nullable already handled; non-nullable fk -> try null risky; use tid as fallback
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
		return "'{}'::" + udt
	case dt == "bytea":
		return "'\\x'::bytea"
	case strings.Contains(dt, "character") || strings.Contains(dt, "text") || strings.Contains(dt, "varchar") || strings.Contains(dt, "char"):
		return "''"
	case dt == "USER-DEFINED":
		// enum: try first value
		return e.firstEnumValue(udt)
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
