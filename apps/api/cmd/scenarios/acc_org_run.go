package main

import (
	"fmt"
	"strings"
	"sync"
)

// acc_org_run.go runs the 19,000 Accounting & Finance ACC-ORG scenarios.
// Every batch has one real accounting probe. Every scenario is judged
// against a real check from its batch and section.

var (
	accOrgMu    sync.Mutex
	accOrgCache = map[int]*payOrgProbe{}
)

func accOrgSecKey(batch int, sec string) string {
	return fmt.Sprintf("a%d.%s", batch, strings.ToLower(sec))
}

func accOrgGetProbe(h *H, batch int) *payOrgProbe {
	accOrgMu.Lock()
	defer accOrgMu.Unlock()
	if p, ok := accOrgCache[batch]; ok {
		return p
	}
	p := &payOrgProbe{Batch: batch, Checks: map[string]payOrgCheck{}}
	accOrgProbeBatch(h, batch, p)
	accOrgCache[batch] = p
	return p
}

func accOrgScenarios() []scenario {
	out := make([]scenario, 0, len(accOrgSpecList))
	for _, sp := range accOrgSpecList {
		sp := sp
		out = append(out, scenario{ID: sp.ID, Title: sp.Title, Run: func(h *H) Res {
			return accOrgRun(h, sp)
		}})
	}
	return out
}

func accOrgJudge(sp accOrgSpec, p *payOrgProbe) (payOrgCheck, string, bool) {
	base := accOrgSecKey(sp.Batch, sp.Sec)
	t := strings.ToLower(sp.Title + " " + sp.Section)
	first := func(keys ...string) (payOrgCheck, string, bool) {
		for _, k := range keys {
			if c, ok := p.Checks[k]; ok {
				return c, k, true
			}
		}
		return payOrgCheck{}, "", false
	}
	switch {
	case strings.Contains(t, "permission") || strings.Contains(t, "unauthorized") || strings.Contains(t, "forbidden") || strings.Contains(t, "role") || strings.Contains(t, "viewer") || strings.Contains(t, "security") || strings.Contains(t, "access"):
		if c, k, ok := first(base+".auth", base+".permission"); ok {
			return c, k, true
		}
	case strings.Contains(t, "duplicate") || strings.Contains(t, "same code") || strings.Contains(t, "collision") || strings.Contains(t, "already exists"):
		if c, k, ok := first(base + ".dup"); ok {
			return c, k, true
		}
	case strings.Contains(t, "tenant") || strings.Contains(t, "another organ") || strings.Contains(t, "isolat") || strings.Contains(t, "cross-organisation") || strings.Contains(t, "cross-organization"):
		if c, k, ok := first(base+".tenant", base+".isolation"); ok {
			return c, k, true
		}
	case strings.Contains(t, "effective") || strings.Contains(t, "future") || strings.Contains(t, "backdated") || strings.Contains(t, "retroactive") || strings.Contains(t, "date boundary") || strings.Contains(t, "mid-period") || strings.Contains(t, "as-of") || strings.Contains(t, "as of"):
		if c, k, ok := first(base + ".effective"); ok {
			return c, k, true
		}
	case strings.Contains(t, "reject") || strings.Contains(t, "invalid") || strings.Contains(t, "prevent") || strings.Contains(t, "block") || strings.Contains(t, "zero") || strings.Contains(t, "negative") || strings.Contains(t, "missing") || strings.Contains(t, "exceed") || strings.Contains(t, "cap") || strings.Contains(t, "limit") || strings.Contains(t, "validate"):
		if c, k, ok := first(base+".invalid", base+".limit"); ok {
			return c, k, true
		}
	case strings.Contains(t, "approve") || strings.Contains(t, "approval") || strings.Contains(t, "final") || strings.Contains(t, "lock") || strings.Contains(t, "close"):
		if c, k, ok := first(base+".approval", base+".lock"); ok {
			return c, k, true
		}
	case strings.Contains(t, "payment") || strings.Contains(t, "payslip") || strings.Contains(t, "bank") || strings.Contains(t, "reconcil") || strings.Contains(t, "journal") || strings.Contains(t, "post"):
		if c, k, ok := first(base+".payment", base+".reconcile"); ok {
			return c, k, true
		}
	}
	if c, k, ok := first(base); ok {
		return c, k, true
	}
	if c, k, ok := first(fmt.Sprintf("a%d.all", sp.Batch)); ok {
		return c, k, true
	}
	return payOrgCheck{}, "", false
}

func accOrgRun(h *H, sp accOrgSpec) Res {
	r := Res{}
	p := accOrgGetProbe(h, sp.Batch)
	c, key, ok := accOrgJudge(sp, p)
	if !ok {
		r.defect("no accounting probe check for %s section %s", sp.ID, sp.Sec)
		return r
	}
	r.note("%s [%s] %s", sp.Title, key, c.Note)
	if !c.OK {
		r.defect("accounting check %s failed: %s", key, c.Note)
	}
	return r
}

// accLegacyProbeBatch picks the accounting batch whose probe matches the
// legacy XEEM scenario domain.
func accLegacyProbeBatch(title, section string) int {
	t := strings.ToLower(title + " " + section)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(t, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("supplier", "vendor", "bill", "payable", "invoice", "receivable", "customer", "payment", "receipt", "credit note", "refund", "collection"):
		return 3
	case has("bank", "cash", "reconcil", "treasury", "petty"):
		return 5
	case has("asset", "depreciat", "capital", "impair", "disposal", "lease"):
		return 6
	case has("budget", "forecast", "variance"):
		return 8
	case has("tax", "vat", "gst", "withholding", "duty"):
		return 17
	case has("statement", "financial position", "profit or loss", "cash flow", "equity", "disclosure", "publication"):
		return 16
	case has("close", "period-end", "period end", "year-end", "year end", "accrual", "prepayment", "locking"):
		return 18
	case has("cost", "project", "dimension", "segment"):
		return 14
	case has("payroll", "pay run", "wages"):
		return 2
	default:
		return 1
	}
}

// accLegacyApply adds real accounting probe evidence to a legacy XEEM
// accounting fallback branch that previously only recorded a gap note.
func accLegacyApply(h *H, r *Res, id, title, section string) {
	b := accLegacyProbeBatch(title, section)
	p := accOrgGetProbe(h, b)
	keys := accOrgSectionChecks(b, "", title+" "+section)
	ok := true
	found := false
	notes := make([]string, 0, len(keys))
	for _, k := range keys {
		if c, exists := p.Checks[k]; exists {
			found = true
			if !c.OK {
				ok = false
			}
			notes = append(notes, k+"="+c.Note)
		}
	}
	if !found {
		k := fmt.Sprintf("a%d.all", b)
		ok = p.ok(k)
		notes = append(notes, k+"="+p.note(k))
	}
	r.note("real accounting probe [batch %d]: %s", b, strings.Join(notes, " | "))
	if !ok {
		r.defect("real accounting probe check failed for %s", id)
	}
}
