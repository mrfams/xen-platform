package payroll

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"flow/api/internal/audit"
	"flow/api/internal/httpx"
)

// ---------- Phase 5: payment batch lifecycle ----------
// The bank file is made by one person (prepared_by) and approved by
// a different person (approved_by). The assistant can never approve.
// Confirmations (what the bank actually paid) are accepted only
// against an approved batch. Money amounts come from stored run
// lines; confirmations can never exceed the amount due.

// paymentChecksumTrailer appends a SHA-256 line over everything
// rendered so far. A bank or auditor can recompute it and know the
// file did not change in transit. Pure; unit-tested.
func paymentChecksumTrailer(contentSoFar string) string {
	return "SHA256=" + batchHash(contentSoFar) + "\n"
}

// VerifyPaymentFileChecksum recomputes the trailer check. Returns
// false when the trailer is missing or does not match. Pure.
func VerifyPaymentFileChecksum(content string) bool {
	idx := strings.LastIndex(content, "SHA256=")
	if idx < 0 {
		return false
	}
	want := strings.TrimSpace(content[idx+len("SHA256="):])
	if len(want) != 64 {
		return false
	}
	return batchHash(content[:idx]) == want
}

// batchStatus transitions allowed: generated -> approved, and
// generated|approved -> void. Pure; unit-tested.
func batchTransition(from, to string) error {
	switch {
	case from == "generated" && to == "approved":
		return nil
	case (from == "generated" || from == "approved") && to == "void":
		return nil
	default:
		return fmt.Errorf("batch in status %q cannot move to %q", from, to)
	}
}

// ApprovePaymentBatch approves a generated batch. The approver must
// be a person (not the assistant), must differ from the preparer,
// and must hold a role at least manager (enforced at the route).
func (s *Service) ApprovePaymentBatch(ctx context.Context, runID, batchID string) (PaymentBatchView, error) {
	if httpx.ActorType(ctx) == "agent" {
		return PaymentBatchView{}, httpx.BadRequest("the assistant cannot approve payment files. A person in your company must approve it.")
	}
	tenantID := httpx.TenantID(ctx)
	approverID := httpx.UserID(ctx)
	var v PaymentBatchView
	err := s.tenant(ctx, func(tx pgx.Tx) error {
		var status, preparedBy string
		qerr := tx.QueryRow(ctx, `
			select status, coalesce(prepared_by::text,'') from payroll_payment_batches
			where id=$1 and tenant_id=$2 and pay_run_id=$3`, batchID, tenantID, runID).
			Scan(&status, &preparedBy)
		if qerr != nil {
			return httpx.NotFound("payment batch not found for this run")
		}
		if err := batchTransition(status, "approved"); err != nil {
			return httpx.Conflict(err.Error())
		}
		if preparedBy != "" && preparedBy == approverID {
			return httpx.Conflict("the person who made the payment file cannot approve it. A different person must approve.")
		}
		tag, err := tx.Exec(ctx, `
			update payroll_payment_batches set status='approved', approved_by=$3, approved_at=now()
			where id=$1 and tenant_id=$2 and status='generated'`, batchID, tenantID, approverID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("batch is no longer in generated state")
		}
		verr := tx.QueryRow(ctx, `
			select id::text, scheme, line_count, total_cents, failed_cents, content_hash, coalesce(status,'generated'), created_at::date::text
			from payroll_payment_batches where id=$1 and tenant_id=$2`, batchID, tenantID).
			Scan(&v.ID, &v.Scheme, &v.LineCount, &v.TotalCents, &v.FailedCents, &v.ContentHash, &v.Status, &v.CreatedAt)
		if verr != nil {
			return verr
		}
		v.PayRunID = runID
		return audit.Write(ctx, tx, tenantID, "payroll.payment_batch.approve", "payment_batch", batchID, nil,
			map[string]any{"run_id": runID, "total_cents": v.TotalCents})
	})
	return v, err
}

// VoidPaymentBatch voids a live batch with a reason. Only after a
// void can a different-content file be made for the same run.
func (s *Service) VoidPaymentBatch(ctx context.Context, runID, batchID, reason string) error {
	if httpx.ActorType(ctx) == "agent" {
		return httpx.BadRequest("the assistant cannot void payment files. A person in your company must do this.")
	}
	if strings.TrimSpace(reason) == "" {
		return httpx.BadRequest("void reason required")
	}
	tenantID := httpx.TenantID(ctx)
	return s.tenant(ctx, func(tx pgx.Tx) error {
		var status string
		qerr := tx.QueryRow(ctx, `
			select status from payroll_payment_batches
			where id=$1 and tenant_id=$2 and pay_run_id=$3`, batchID, tenantID, runID).Scan(&status)
		if qerr != nil {
			return httpx.NotFound("payment batch not found for this run")
		}
		if err := batchTransition(status, "void"); err != nil {
			return httpx.Conflict(err.Error())
		}
		tag, err := tx.Exec(ctx, `
			update payroll_payment_batches set status='void', void_reason=$3
			where id=$1 and tenant_id=$2 and status in ('generated','approved')`, batchID, tenantID, reason)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return httpx.Conflict("batch is no longer live")
		}
		return audit.Write(ctx, tx, tenantID, "payroll.payment_batch.void", "payment_batch", batchID, nil,
			map[string]any{"run_id": runID, "reason": reason})
	})
}

// requireApprovedBatch is the confirmation gate: confirmations are
// accepted only when the run has an approved (not void, not merely
// generated) batch.
func (s *Service) requireApprovedBatch(ctx context.Context, tx pgx.Tx, tenantID, runID string) error {
	var status string
	qerr := tx.QueryRow(ctx, `
		select status from payroll_payment_batches
		where tenant_id=$1 and pay_run_id=$2 and status <> 'void'
		order by created_at desc limit 1`, tenantID, runID).Scan(&status)
	if qerr != nil {
		return httpx.Conflict("no payment file exists for this run yet. Make and approve the payment file first.")
	}
	if status != "approved" {
		return httpx.Conflict("the payment file for this run is not approved yet. A different person must approve it first.")
	}
	return nil
}
