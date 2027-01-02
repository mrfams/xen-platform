package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"xeem/api/internal/db"
	"xeem/api/internal/migrations"
)

type scenario struct {
	ID    string
	Title string
	Run   func(h *H) Res
}

func runOne(h *H, sc scenario) (res Res) {
	res = Res{ID: sc.ID, Title: sc.Title}
	defer func() {
		if r := recover(); r != nil {
			res.Fatal = fmt.Sprintf("panic: %v", r)
		}
		res.finalise()
	}()
	out := sc.Run(h)
	out.ID = sc.ID
	out.Title = sc.Title
	return out
}

func main() {
	url := os.Getenv("XEEM_SCENARIO_DATABASE_URL")
	if url == "" {
		url = "postgres://xeem@127.0.0.1:5434/postgres?sslmode=disable"
	}
	outPath := os.Args[1]
	filter := ""
	if len(os.Args) > 2 {
		filter = os.Args[2]
	}
	ctx := context.Background()
	store, err := db.New(ctx, url)
	if err != nil {
		fmt.Fprintln(os.Stderr, "connect:", err)
		os.Exit(1)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
	h := newH(store)

	all := []scenario{}
	all = append(all, orgScenarios()...)
	all = append(all, hrScenarios()...)
	all = append(all, hrOrgScenarios()...)
	all = append(all, comScenarios()...)
	all = append(all, payScenariosA()...)
	all = append(all, payScenariosB()...)
	all = append(all, payScenariosC()...)
	all = append(all, payScenariosEXT()...)
	all = append(all, lifeScenariosA()...)
	all = append(all, lifeScenariosB()...)
	all = append(all, lifeScenariosC()...)
	all = append(all, lifeScenariosD()...)
	all = append(all, lifeScenariosE()...)
	all = append(all, opsScenarioIDs()...)
	all = append(all, compScenarios()...)
	all = append(all, accScenarios()...)
	all = append(all, b7Scenarios()...)
	all = append(all, b8Scenarios()...)
	all = append(all, b9Scenarios()...)
	all = append(all, payOrgScenarios()...)
	all = append(all, accOrgScenarios()...)

	filters := strings.Split(filter, ",")
	var results []Res
	pass, defect, gap, failed := 0, 0, 0, 0
	for _, sc := range all {
		if filter != "" {
			matched := false
			for _, f := range filters {
				if strings.HasPrefix(sc.ID, f) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		r := runOne(h, sc)
		results = append(results, r)
		fmt.Printf("%-8s %-28s %s (%d evidence, %d defects, %d gaps)\n", r.ID, r.Status, r.Title, len(r.Evidence), len(r.Defects), len(r.Gaps))
		if r.Fatal != "" {
			failed++
			fmt.Println("   FATAL:", r.Fatal)
		}
		for _, d := range r.Defects {
			fmt.Println("   DEFECT:", trunc(d, 220))
		}
		for _, g := range r.Gaps {
			fmt.Println("   GAP:   ", trunc(g, 220))
		}
		switch r.Status {
		case "PASS":
			pass++
		case "DEFECT":
			defect++
		case "GAP":
			gap++
		default:
			failed++
		}
	}
	if err := writeResults(outPath, results); err != nil {
		fmt.Fprintln(os.Stderr, "write results:", err)
		os.Exit(1)
	}
	fmt.Printf("\nTOTAL %d | PASS %d | DEFECT %d | GAP %d | HARNESS_ERROR %d\n", len(results), pass, defect, gap, failed)
}
