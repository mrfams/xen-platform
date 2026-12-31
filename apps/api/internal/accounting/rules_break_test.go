package accounting

import (
	"strings"
	"testing"
)

// These tests guard the one rule set every posting path shares. Each case is
// written so that a plausible mistake in the rule (a swapped total, a missing
// check, an off-by-one line count) makes the test fail.
func TestValidateJournalLinesGuards(t *testing.T) {
	cases := []struct {
		name    string
		lines   []JournalLineInput
		wantErr string
	}{
		{
			name: "balanced pair passes",
			lines: []JournalLineInput{
				{AccountCode: "1100", DebitCents: 10000},
				{AccountCode: "4010", CreditCents: 10000},
			},
		},
		{
			name: "three lines that add to the cent pass",
			lines: []JournalLineInput{
				{AccountCode: "1100", DebitCents: 33},
				{AccountCode: "1100", DebitCents: 33},
				{AccountCode: "1100", DebitCents: 34},
				{AccountCode: "4010", CreditCents: 100},
			},
		},
		{
			name: "one cent out fails",
			lines: []JournalLineInput{
				{AccountCode: "1100", DebitCents: 10001},
				{AccountCode: "4010", CreditCents: 10000},
			},
			wantErr: "unbalanced",
		},
		{
			name: "a line with both sides set fails",
			lines: []JournalLineInput{
				{AccountCode: "1100", DebitCents: 5000, CreditCents: 5000},
				{AccountCode: "4010", CreditCents: 5000},
			},
			wantErr: "exactly one of debit or credit",
		},
		{
			name: "a line with neither side set fails",
			lines: []JournalLineInput{
				{AccountCode: "1100"},
				{AccountCode: "4010", CreditCents: 10},
			},
			wantErr: "exactly one of debit or credit",
		},
		{
			name:    "a single line fails",
			lines:   []JournalLineInput{{AccountCode: "1100", DebitCents: 10}},
			wantErr: "at least 2 lines",
		},
		{
			name:    "no lines fails",
			lines:   nil,
			wantErr: "at least 2 lines",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			td, tc, err := validateJournalLines(c.lines)
			if c.wantErr == "" {
				if err != nil {
					t.Fatalf("want pass, got %v", err)
				}
				if td != tc {
					t.Fatalf("passing journal is not balanced: %d vs %d", td, tc)
				}
				return
			}
			if err == nil {
				t.Fatalf("want error containing %q, got pass", c.wantErr)
			}
			if !strings.Contains(err.Error(), c.wantErr) {
				t.Fatalf("want error containing %q, got %q", c.wantErr, err.Error())
			}
			if td != 0 || tc != 0 {
				t.Fatalf("a failed check must not report totals, got %d/%d", td, tc)
			}
		})
	}
}

// Totals must come from the lines, not from the last line seen. A mutation
// that returns only the final amount breaks this case.
func TestValidateJournalLinesReturnsFullTotals(t *testing.T) {
	td, tc, err := validateJournalLines([]JournalLineInput{
		{AccountCode: "5010", DebitCents: 12345},
		{AccountCode: "5020", DebitCents: 755},
		{AccountCode: "2110", CreditCents: 12345},
		{AccountCode: "2100", CreditCents: 755},
	})
	if err != nil {
		t.Fatalf("want pass, got %v", err)
	}
	if td != 13100 || tc != 13100 {
		t.Fatalf("want 13100/13100, got %d/%d", td, tc)
	}
}

// A reversal mirrors every line and must stay balanced. This is the rule that
// makes a reversal always cancel its original.
func TestReversalMirrorStaysBalanced(t *testing.T) {
	original := []JournalLineInput{
		{AccountCode: "1100", DebitCents: 20000},
		{AccountCode: "4010", CreditCents: 18000},
		{AccountCode: "2105", CreditCents: 2000},
	}
	mirror := make([]JournalLineInput, len(original))
	for i, l := range original {
		mirror[i] = JournalLineInput{AccountCode: l.AccountCode, DebitCents: l.CreditCents, CreditCents: l.DebitCents}
	}
	if _, _, err := validateJournalLines(mirror); err != nil {
		t.Fatalf("mirror must balance, got %v", err)
	}
	// Sum of original plus mirror over every account must be zero.
	net := map[string]int64{}
	for _, l := range append(original, mirror...) {
		net[l.AccountCode] += l.DebitCents - l.CreditCents
	}
	for acct, v := range net {
		if v != 0 {
			t.Fatalf("account %s does not cancel: %d", acct, v)
		}
	}
}
