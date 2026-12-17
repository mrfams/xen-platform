// dbcheck prints which tables exist in the database. It is a local
// developer tool: it reads the catalog only and changes nothing.
package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		fmt.Println("DATABASE_URL is not set")
		os.Exit(1)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		fmt.Println("connect:", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, `select table_name from information_schema.tables
		where table_schema = 'public' order by table_name`)
	if err != nil {
		fmt.Println("query:", err)
		os.Exit(1)
	}
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			fmt.Println("scan:", err)
			os.Exit(1)
		}
		names = append(names, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		fmt.Println("rows:", err)
		os.Exit(1)
	}
	sort.Strings(names)

	filter := strings.Join(os.Args[1:], " ")
	if filter == "" {
		fmt.Println(strings.Join(names, " "))
		fmt.Printf("\n%d tables\n", len(names))
		return
	}
	want := strings.Fields(filter)
	have := map[string]bool{}
	for _, n := range names {
		have[n] = true
	}
	missing := 0
	for _, w := range want {
		if have[w] {
			fmt.Printf("OK      %s\n", w)
		} else {
			fmt.Printf("MISSING %s\n", w)
			missing++
		}
	}
	if missing > 0 {
		os.Exit(2)
	}
}
