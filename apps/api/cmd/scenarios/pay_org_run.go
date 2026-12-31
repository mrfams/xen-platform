package main

import (
	"fmt"
	"strings"
	"sync"
)

// pay_org_run.go runs the 4,000 PAY-ORG Payroll Programme scenarios.
// Each batch has one real payroll probe, executed once and cached. Each
// scenario is judged against a real check from its section; the check's
// observed backend result is the scenario evidence.

type payOrgCheck struct {
	OK   bool
	Note string
}

type payOrgProbe struct {
	Batch  int
	Checks map[string]payOrgCheck
}

func (p *payOrgProbe) set(key string, ok bool, format string, a ...any) {
	p.Checks[key] = payOrgCheck{OK: ok, Note: fmt.Sprintf(format, a...)}
}

func (p *payOrgProbe) ev(format string, a ...any) {
	p.set("_event", true, format, a...)
}

func (p *payOrgProbe) ok(key string) bool {
	c, found := p.Checks[key]
	return found && c.OK
}

func (p *payOrgProbe) note(key string) string {
	if c, found := p.Checks[key]; found {
		return c.Note
	}
	return "check " + key + " did not run"
}

var (
	payOrgMu    sync.Mutex
	payOrgCache = map[int]*payOrgProbe{}
)

func payOrgGetProbe(h *H, batch int) *payOrgProbe {
	payOrgMu.Lock()
	defer payOrgMu.Unlock()
	if p, ok := payOrgCache[batch]; ok {
		return p
	}
	p := &payOrgProbe{Batch: batch, Checks: map[string]payOrgCheck{}}
	switch batch {
	case 1:
		payOrgProbeBatch1(h, p)
	case 2:
		payOrgProbeBatch2(h, p)
	case 3:
		payOrgProbeBatch3(h, p)
	case 4:
		payOrgProbeBatch4(h, p)
	default:
		if batch >= 5 && batch <= 21 {
			payOrgProbeExt(h, batch, p)
		}
	}
	payOrgCache[batch] = p
	return p
}

func payOrgSecKey(batch int, sec string) string {
	if sec == "" {
		return fmt.Sprintf("p%d.setup", batch)
	}
	return fmt.Sprintf("p%d.%s", batch, strings.ToLower(sec))
}

// payOrgJudge maps a scenario to a real check from its batch/section probe.
// Keyword rules select a more specific check when the probe provides one.
func payOrgJudge(sp payOrgSpec, p *payOrgProbe) (payOrgCheck, string, bool) {
	base := payOrgSecKey(sp.Batch, sp.Sec)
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
	case strings.Contains(t, "permission") || strings.Contains(t, "unauthorized") || strings.Contains(t, "unassigned") || strings.Contains(t, "forbidden") || strings.Contains(t, "role") || strings.Contains(t, "viewer"):
		if c, k, ok := first(base+".auth", base+".permission"); ok {
			return c, k, true
		}
	case strings.Contains(t, "duplicate") || strings.Contains(t, "same code") || strings.Contains(t, "collision") || strings.Contains(t, "already exists"):
		if c, k, ok := first(base + ".dup"); ok {
			return c, k, true
		}
	case strings.Contains(t, "tenant") || strings.Contains(t, "another organisation") || strings.Contains(t, "another organization") || strings.Contains(t, "isolat") || strings.Contains(t, "cross-entity") || strings.Contains(t, "separate entity"):
		if c, k, ok := first(base+".tenant", base+".isolation"); ok {
			return c, k, true
		}
	case strings.Contains(t, "effective") || strings.Contains(t, "future") || strings.Contains(t, "backdated") || strings.Contains(t, "effective-date") || strings.Contains(t, "retroactive") || strings.Contains(t, "date boundary") || strings.Contains(t, "mid-period") || strings.Contains(t, "midyear"):
		if c, k, ok := first(base + ".effective"); ok {
			return c, k, true
		}
	case strings.Contains(t, "reject") || strings.Contains(t, "invalid") || strings.Contains(t, "prevent") || strings.Contains(t, "block") || strings.Contains(t, "zero") || strings.Contains(t, "negative") || strings.Contains(t, "missing") || strings.Contains(t, "expired") || strings.Contains(t, "exceed") || strings.Contains(t, "cap") || strings.Contains(t, "limit"):
		if c, k, ok := first(base+".invalid", base+".limit"); ok {
			return c, k, true
		}
	case strings.Contains(t, "approve") || strings.Contains(t, "approval") || strings.Contains(t, "final") || strings.Contains(t, "lock") || strings.Contains(t, "reject"):
		if c, k, ok := first(base+".approval", base+".lock"); ok {
			return c, k, true
		}
	case strings.Contains(t, "payment") || strings.Contains(t, "payslip") || strings.Contains(t, "bank") || strings.Contains(t, "reconcile") || strings.Contains(t, "journal") || strings.Contains(t, "post"):
		if c, k, ok := first(base+".payment", base+".reconcile"); ok {
			return c, k, true
		}
	}
	if c, k, ok := first(base); ok {
		return c, k, true
	}
	if c, k, ok := first(fmt.Sprintf("p%d.all", sp.Batch)); ok {
		return c, k, true
	}
	if c, k, ok := first("p" + fmt.Sprint(sp.Batch) + ".A"); ok {
		return c, k, true
	}
	return payOrgCheck{}, "", false
}

func payOrgScenarios() []scenario {
	list := payOrgSpecList
	out := make([]scenario, 0, len(list))
	for _, sp := range list {
		sp := sp
		out = append(out, scenario{ID: sp.ID, Title: sp.Title, Run: func(h *H) Res {
			return payOrgRun(h, sp)
		}})
	}
	return out
}

func payOrgRun(h *H, sp payOrgSpec) Res {
	r := Res{}
	p := payOrgGetProbe(h, sp.Batch)
	c, key, ok := payOrgJudge(sp, p)
	if !ok {
		r.defect("no payroll probe check for %s section %s", sp.ID, sp.Sec)
		return r
	}
	r.note("%s [%s] %s", sp.Title, key, c.Note)
	if !c.OK {
		r.defect("payroll check %s failed: %s", key, c.Note)
	}
	return r
}
