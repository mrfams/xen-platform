// dbcols prints the columns of the tables named on the command line.
// Local developer tool: reads the catalog only.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Println("DATABASE_URL is not set")
		os.Exit(1)
	}
	if len(os.Args) < 2 {
		fmt.Println("usage: dbcols table [table...]")
		os.Exit(1)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		fmt.Println("connect:", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	for _, t := range os.Args[1:] {
		rows, err := conn.Query(ctx, `select column_name, data_type
			from information_schema.columns
			where table_schema='public' and table_name=$1
			order by ordinal_position`, t)
		if err != nil {
			fmt.Println(t, "error:", err)
			continue
		}
		var parts []string
		for rows.Next() {
			var name, typ string
			if err := rows.Scan(&name, &typ); err != nil {
				fmt.Println(t, "scan:", err)
				break
			}
			parts = append(parts, name+":"+typ)
		}
		rows.Close()
		if len(parts) == 0 {
			fmt.Printf("%s: (no such table)\n", t)
			continue
		}
		fmt.Printf("%s: %s\n", t, strings.Join(parts, ", "))
	}
}
