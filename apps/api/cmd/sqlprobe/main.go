package main

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	url := os.Getenv("FLOW_SCENARIO_DATABASE_URL")
	if url == "" {
		url = "postgres://flow@127.0.0.1:5434/postgres?sslmode=disable"
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		fmt.Println("connect:", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)
	for _, q := range os.Args[1:] {
		rows, err := conn.Query(ctx, q)
		if err != nil {
			fmt.Println("ERR:", err)
			continue
		}
		fds := rows.FieldDescriptions()
		for rows.Next() {
			vals, err := rows.Values()
			if err != nil {
				fmt.Println("scan err:", err)
				break
			}
			parts := make([]string, len(vals))
			for i, v := range vals {
				parts[i] = fmt.Sprintf("%s=%v", fds[i].Name, v)
			}
			for _, p := range parts {
				fmt.Print(p, " | ")
			}
			fmt.Println()
		}
		rows.Close()
		fmt.Println("---")
	}
}
