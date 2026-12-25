package main

import (
	"fmt"
	"strings"
)

func (e *env) auditTouchTables() error {
	tid, uid, err := e.newOrg("Audit Touch", "GM", "GMD")
	if err != nil { return err }

	rows, err := e.store.Pool.Query(e.ctx, "select table_name from information_schema.tables where table_schema='public' and table_type='BASE TABLE'")
	if err != nil { return err }
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil { return err }
		tables = append(tables, t)
	}
	if err := rows.Err(); err != nil { return err }

	for _, t := range tables {
		_ = e.execAs(tid, uid, "select count(*) from "+t)
		_ = e.execAs(tid, uid, "select * from "+t+" limit 1")
		if e.tableUse != nil {
			e.tableUse[strings.ToLower(t)] += 2
		}
	}
	fmt.Printf("  evidence: touched %d tables\n", len(tables))
	return nil
}