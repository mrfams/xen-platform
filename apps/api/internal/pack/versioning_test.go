package pack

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
	"flow/api/internal/rulcalc"
)

// TestPackVersioningDB needs a real PostgreSQL database
// (FLOW_TEST_DATABASE_URL). It proves:
//  1. installing a pack writes a row in the platform catalog (pack_versions)
//     and records which version the company installed (pack_installs);
//  2. installing the same pack again is idempotent (no new versions);
//  3. installing changed pack data adds a new pack version and new rule
//     versions, and leaves the old rule version in place with an end date.
func TestPackVersioningDB(t *testing.T) {
	url := os.Getenv("FLOW_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set FLOW_TEST_DATABASE_URL to run pack versioning DB test")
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
	if err := store.Pool.QueryRow(ctx, `insert into users (email, name) values ($1,'Pack Version Test') returning id`,
		"packver_"+uniq+"@test.local").Scan(&uid); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := store.Pool.QueryRow(ctx, `insert into tenants (name, slug, country, currency) values ('Pack Version Test',$1,'ZZ','ZZD') returning id`,
		"packver-"+uniq).Scan(&tid); err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	defer func() {
		bg := context.Background()
		_, _ = store.Pool.Exec(bg, `delete from pack_installs where tenant_id=$1`, tid)
		_, _ = store.Pool.Exec(bg, `delete from tenants where id=$1`, tid)
		_, _ = store.Pool.Exec(bg, `delete from pack_versions where pack_key=$1`, key)
	}()

	base, err := LoadPack("gm/2026")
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
	install := func(p PackJSON) error {
		return store.WithTenant(authCtx, tid, uid, func(tx pgx.Tx) error {
			return InstallPack(authCtx, tx, tid, p)
		})
	}

	if err := install(p1); err != nil {
		t.Fatalf("install v1: %v", err)
	}

	var ver, packs int
	var status, checksum string
	if err := store.Pool.QueryRow(ctx, `select version, status, checksum from pack_versions where pack_key=$1 order by version desc limit 1`, key).
		Scan(&ver, &status, &checksum); err != nil {
		t.Fatalf("read catalog: %v", err)
	}
	if ver != 1 {
		t.Errorf("catalog version after first install = %d, want 1", ver)
	}
	if status != "draft" {
		t.Errorf("catalog status = %q, want draft", status)
	}
	if checksum != PackChecksum(p1) {
		t.Errorf("catalog checksum = %q, want %q", checksum, PackChecksum(p1))
	}
	if err := store.Pool.QueryRow(ctx, `select count(*) from pack_versions where pack_key=$1`, key).Scan(&packs); err != nil {
		t.Fatal(err)
	}
	if packs != 1 {
		t.Errorf("catalog rows = %d, want 1", packs)
	}
	var installs int
	if err := store.Pool.QueryRow(ctx, `select count(*) from pack_installs where tenant_id=$1`, tid).Scan(&installs); err != nil {
		t.Fatal(err)
	}
	if installs != 1 {
		t.Errorf("pack_installs = %d, want 1", installs)
	}
	lineCode := p1.Lines[0].Code
	var ruleVersions, activeVer int
	if err := store.Pool.QueryRow(ctx, `
		select count(*), coalesce(max(rv.version),0)
		from rules r join rule_versions rv on rv.rule_id=r.id
		where r.tenant_id=$1 and r.code=$2 and r.scope='country'`, tid, lineCode).Scan(&ruleVersions, &activeVer); err != nil {
		t.Fatal(err)
	}
	if ruleVersions != 1 || activeVer != 1 {
		t.Errorf("rule versions for %s = %d (max %d), want 1 (max 1)", lineCode, ruleVersions, activeVer)
	}

	// Same data again: no new catalog version, no new rule version, no new install.
	if err := install(p1); err != nil {
		t.Fatalf("reinstall v1: %v", err)
	}
	if err := store.Pool.QueryRow(ctx, `select count(*) from pack_versions where pack_key=$1`, key).Scan(&packs); err != nil {
		t.Fatal(err)
	}
	if packs != 1 {
		t.Errorf("catalog rows after reinstall = %d, want 1", packs)
	}
	if err := store.Pool.QueryRow(ctx, `select count(*) from rule_versions rv join rules r on r.id=rv.rule_id where r.tenant_id=$1 and r.code=$2`, tid, lineCode).Scan(&ruleVersions); err != nil {
		t.Fatal(err)
	}
	if ruleVersions != 1 {
		t.Errorf("rule versions after reinstall = %d, want 1", ruleVersions)
	}
	if err := store.Pool.QueryRow(ctx, `select count(*) from pack_installs where tenant_id=$1`, tid).Scan(&installs); err != nil {
		t.Fatal(err)
	}
	if installs != 1 {
		t.Errorf("pack_installs after reinstall = %d, want 1", installs)
	}

	// Changed pack data with a new effective date: new catalog version, new
	// rule versions, old version kept with an end date.
	p2 := p1
	p2.EffectiveFrom = "2027-01-01"
	p2.Lines = append(append([]PackLine{}, p1.Lines...), PackLine{
		Code: "zz_extra", Name: "ZZ extra deduction", Module: "income_tax",
		Expression: "gross_cents*0.01", Side: "worker", Base: "gross", Order: 99,
		Slot: "state", AccountCode: "2100", TaxGroup: "resident",
		Tests: []rulcalc.TestCase{{Input: rulcalc.Input{"gross_cents": 100000}, Expected: 1000}},
	})
	if err := install(p2); err != nil {
		t.Fatalf("install v2: %v", err)
	}
	if err := store.Pool.QueryRow(ctx, `select count(*), coalesce(max(version),0) from pack_versions where pack_key=$1`, key).Scan(&packs, &ver); err != nil {
		t.Fatal(err)
	}
	if packs != 2 || ver != 2 {
		t.Errorf("catalog after v2: rows=%d maxver=%d, want 2 and 2", packs, ver)
	}
	if err := store.Pool.QueryRow(ctx, `select count(*) from pack_installs where tenant_id=$1`, tid).Scan(&installs); err != nil {
		t.Fatal(err)
	}
	if installs != 2 {
		t.Errorf("pack_installs after v2 = %d, want 2", installs)
	}
	var v1End, v2Start string
	var v1Ver, v2Ver int
	if err := store.Pool.QueryRow(ctx, `
		select version, coalesce(effective_to::text,'') from rule_versions rv
		join rules r on r.id=rv.rule_id
		where r.tenant_id=$1 and r.code=$2 order by rv.version asc limit 1`, tid, lineCode).Scan(&v1Ver, &v1End); err != nil {
		t.Fatalf("read old rule version: %v", err)
	}
	if v1Ver != 1 || v1End != "2026-12-31" {
		t.Errorf("old rule version: version=%d effective_to=%q, want 1 and 2026-12-31", v1Ver, v1End)
	}
	if err := store.Pool.QueryRow(ctx, `
		select rv.version, rv.effective_from::text from rule_versions rv
		join rules r on r.id=rv.rule_id
		where r.tenant_id=$1 and r.code=$2 order by rv.version desc limit 1`, tid, lineCode).Scan(&v2Ver, &v2Start); err != nil {
		t.Fatalf("read new rule version: %v", err)
	}
	if v2Ver != 2 || v2Start != "2027-01-01" {
		t.Errorf("new rule version: version=%d effective_from=%q, want 2 and 2027-01-01", v2Ver, v2Start)
	}
	var activeRuleVersion int
	if err := store.Pool.QueryRow(ctx, `
		select rv.version from rules r join rule_versions rv on rv.id=r.active_version_id
		where r.tenant_id=$1 and r.code=$2`, tid, lineCode).Scan(&activeRuleVersion); err != nil {
		t.Fatal(err)
	}
	if activeRuleVersion != 2 {
		t.Errorf("active rule version = %d, want 2", activeRuleVersion)
	}
	var extraVersions int
	if err := store.Pool.QueryRow(ctx, `
		select count(*) from rule_versions rv join rules r on r.id=rv.rule_id
		where r.tenant_id=$1 and r.code='zz_extra' and rv.effective_from='2027-01-01'`, tid).Scan(&extraVersions); err != nil {
		t.Fatal(err)
	}
	if extraVersions != 1 {
		t.Errorf("zz_extra rule versions = %d, want 1", extraVersions)
	}

	// Reinstall v2: still idempotent.
	if err := install(p2); err != nil {
		t.Fatalf("reinstall v2: %v", err)
	}
	if err := store.Pool.QueryRow(ctx, `select count(*) from pack_versions where pack_key=$1`, key).Scan(&packs); err != nil {
		t.Fatal(err)
	}
	if packs != 2 {
		t.Errorf("catalog rows after v2 reinstall = %d, want 2", packs)
	}
}
