package payroll

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/db"
	"flow/api/internal/httpx"
	"flow/api/internal/migrations"
	"flow/api/internal/pack"
	"flow/api/internal/rulcalc"
	"flow/api/internal/rules"
)

// TestPayrollUsesRuleVersionForPeriodDate needs a real PostgreSQL database
// (FLOW_TEST_DATABASE_URL). It proves that after a new pack version is
// installed with a later effective date:
//   - a pay run for the old period loads the old statutory rules (v1);
//   - a pay run for the new period loads the new statutory rules (v2);
//   - each statutory line carries its rule version and pack version label.
func TestPayrollUsesRuleVersionForPeriodDate(t *testing.T) {
	url := os.Getenv("FLOW_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set FLOW_TEST_DATABASE_URL to run payroll rule version DB test")
	}
	ctx := context.Background()
	store, err := db.New(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, migrations.FS, migrations.Dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	uniq := fmt.Sprintf("%d", time.Now().UnixNano())
	key := "zz-" + uniq
	var uid, tid string
	if err := store.Pool.QueryRow(ctx, `insert into users (email, name) values ($1,'Payroll Version Test') returning id`,
		"payver_"+uniq+"@test.local").Scan(&uid); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := store.Pool.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ('Payroll Version Test',$1,'ZZ','ZZD') returning id`,
		"payver-"+uniq).Scan(&tid); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	defer func() {
		bg := context.Background()
		_, _ = store.Pool.Exec(bg, `delete from pack_installs where tenant_id=$1`, tid)
		_, _ = store.Pool.Exec(bg, `delete from tenants where id=$1`, tid)
		_, _ = store.Pool.Exec(bg, `delete from pack_versions where pack_key=$1`, key)
	}()

	base, err := pack.LoadPack("gm/2026")
	if err != nil {
		t.Fatalf("load gm pack: %v", err)
	}
	p1 := base
	p1.Key = key
	p1.Country = "ZZ"
	p1.Currency = "ZZD"
	p1.Status = "draft"
	p1.EffectiveFrom = "2026-01-01"
	p1.EffectiveTo = nil

	authCtx := httpx.WithAuth(ctx, tid, uid, "owner", "user")
	install := func(p pack.PackJSON) error {
		return store.WithTenant(authCtx, tid, uid, func(tx pgx.Tx) error {
			return pack.InstallPack(authCtx, tx, tid, p)
		})
	}
	if err := install(p1); err != nil {
		t.Fatalf("install v1: %v", err)
	}

	p2 := p1
	p2.EffectiveFrom = "2027-01-01"
	p2.Lines = append(append([]pack.PackLine{}, p1.Lines...), pack.PackLine{
		Code: "zz_extra", Name: "ZZ extra deduction", Module: "income_tax",
		Expression: "gross_cents*0.01", Side: "worker", Base: "gross", Order: 99,
		Slot: "state", AccountCode: "2100", TaxGroup: "resident",
		Tests: []rulcalc.TestCase{{Input: rulcalc.Input{"gross_cents": 100000}, Expected: 1000}},
	})
	if err := install(p2); err != nil {
		t.Fatalf("install v2: %v", err)
	}

	svc := &Service{Store: store, Rules: &rules.Service{Store: store}}
	load := func(on string) []StatutoryLine {
		t.Helper()
		var out []StatutoryLine
		if err := store.WithTenant(authCtx, tid, uid, func(tx pgx.Tx) error {
			var lerr error
			out, lerr = svc.loadStatutoryLines(authCtx, tx, tid, on)
			return lerr
		}); err != nil {
			t.Fatalf("loadStatutoryLines(%s): %v", on, err)
		}
		return out
	}

	old := load("2026-06-01")
	if len(old) == 0 {
		t.Fatal("2026-06-01: no statutory lines loaded")
	}
	oldByCode := map[string]StatutoryLine{}
	for _, l := range old {
		oldByCode[l.Code] = l
	}
	if _, ok := oldByCode["zz_extra"]; ok {
		t.Error("2026-06-01 must not load zz_extra (effective 2027-01-01)")
	}
	lineCode := p1.Lines[0].Code
	oldLine, ok := oldByCode[lineCode]
	if !ok {
		t.Fatalf("2026-06-01: line %s missing", lineCode)
	}
	if oldLine.RuleVersion != 1 || oldLine.PackVersion != key+"@v1" || oldLine.PackVersionID == "" || oldLine.RuleVersionID == "" {
		t.Errorf("old period line: version=%d pack=%q pvID=%q rvID=%q, want version 1 and pack %s@v1 with IDs",
			oldLine.RuleVersion, oldLine.PackVersion, oldLine.PackVersionID, oldLine.RuleVersionID, key)
	}

	cur := load("2027-06-01")
	if len(cur) == 0 {
		t.Fatal("2027-06-01: no statutory lines loaded")
	}
	curByCode := map[string]StatutoryLine{}
	for _, l := range cur {
		curByCode[l.Code] = l
	}
	extra, ok := curByCode["zz_extra"]
	if !ok {
		t.Error("2027-06-01 must load zz_extra (effective 2027-01-01)")
	} else if extra.Expression != "gross_cents*0.01" || extra.PackVersion != key+"@v2" || extra.RuleVersion != 1 {
		t.Errorf("zz_extra line: expr=%q pack=%q version=%d, want gross_cents*0.01, %s@v2, 1",
			extra.Expression, extra.PackVersion, extra.RuleVersion, key)
	}
	curLine, ok := curByCode[lineCode]
	if !ok {
		t.Fatalf("2027-06-01: line %s missing", lineCode)
	}
	if curLine.RuleVersion != 2 || curLine.PackVersion != key+"@v2" || curLine.PackVersionID == "" {
		t.Errorf("new period line: version=%d pack=%q, want version 2 and pack %s@v2",
			curLine.RuleVersion, curLine.PackVersion, key)
	}
	if curLine.RuleVersionID == oldLine.RuleVersionID {
		t.Error("new period line reused the old rule version id; want a distinct version")
	}
}
