package app

import "strings"

// requiredPermission maps a legacy role-guarded API route to a granular
// permission. New organization, member, invitation, role, and ownership
// handlers enforce their own permissions inside the handler. Routes not
// listed here keep their existing role-rank checks.
func requiredPermission(method, path string) string {
	read := method == "GET" || method == "HEAD"
	switch {
	// Organization structure and people.
	case path == "/v1/entities" || strings.HasPrefix(path, "/v1/entities/"):
		if read {
			return "org.read"
		}
		return "org.update"
	case path == "/v1/departments" || strings.HasPrefix(path, "/v1/departments/"):
		if read {
			return "org.read"
		}
		if strings.HasSuffix(path, "/meta") {
			return "org.update"
		}
		return "people.manage"
	case path == "/v1/cost-centers" || strings.HasPrefix(path, "/v1/cost-centers/"):
		if read {
			return "org.read"
		}
		return "org.update"
	case path == "/v1/projects" || strings.HasPrefix(path, "/v1/projects/"):
		if read {
			return "org.read"
		}
		return "org.update"
	case path == "/v1/positions" || strings.HasPrefix(path, "/v1/positions/"):
		if read {
			return "people.read"
		}
		return "people.manage"
	case path == "/v1/org-chart" || path == "/v1/reports/headcount":
		return "people.read"
	case strings.HasPrefix(path, "/v1/org/"):
		if read {
			return "org.read"
		}
		return "people.manage"
	case path == "/v1/worker-types" || strings.HasPrefix(path, "/v1/worker-types/"):
		if read {
			return "org.read"
		}
		return "people.manage"
	case strings.HasPrefix(path, "/v1/employees"):
		if read {
			// Tax profiles, role history and documents carry sensitive pay data.
			if strings.HasSuffix(path, "/tax-profile") || strings.HasSuffix(path, "/role-history") {
				return "people.sensitive"
			}
			return "people.read"
		}
		return "people.manage"
	case strings.HasPrefix(path, "/v1/memberships/") && strings.HasSuffix(path, "/link-employee"):
		return "members.manage"
	case strings.HasPrefix(path, "/v1/leave-requests"), strings.HasPrefix(path, "/v1/time-entries"),
		strings.HasPrefix(path, "/v1/profile-changes"), strings.HasPrefix(path, "/v1/shifts"):
		if read {
			return "people.read"
		}
		return "people.manage"

	// Finance.
	case strings.HasPrefix(path, "/v1/bills"):
		if read {
			return "finance.read"
		}
		if strings.Contains(path, "/approve") {
			return "finance.approve"
		}
		if strings.HasSuffix(path, "/post") {
			return "finance.post"
		}
		if method == "DELETE" {
			return "finance.delete"
		}
		return "finance.create"
	case strings.HasPrefix(path, "/v1/invoices"):
		if read {
			return "finance.read"
		}
		if strings.HasSuffix(path, "/void") || method == "DELETE" {
			return "finance.delete"
		}
		return "finance.create"
	case strings.HasPrefix(path, "/v1/credit-notes"):
		if read {
			return "finance.read"
		}
		return "finance.create"
	case strings.HasPrefix(path, "/v1/expenses"):
		if read {
			return "finance.read"
		}
		if strings.Contains(path, "/approve") {
			return "finance.approve"
		}
		return "finance.create"
	case strings.HasPrefix(path, "/v1/journal-entries"), strings.HasPrefix(path, "/v1/journals"):
		if read {
			return "finance.read"
		}
		return "finance.create"
	case strings.HasPrefix(path, "/v1/payments"):
		if read {
			return "finance.read"
		}
		if strings.HasPrefix(path, "/v1/payments/") && strings.HasSuffix(path, "/reverse") {
			return "finance.pay"
		}
		return "finance.pay"
	case strings.HasPrefix(path, "/v1/periods"):
		if read {
			return "finance.read"
		}
		if strings.HasSuffix(path, "/lock") || strings.HasSuffix(path, "/checklist") {
			return "finance.post"
		}
		return "finance.update"
	case strings.HasPrefix(path, "/v1/reports/payroll") || strings.HasPrefix(path, "/v1/reports/overtime") ||
		strings.HasPrefix(path, "/v1/reports/allowance") || strings.HasPrefix(path, "/v1/reports/salary") ||
		strings.HasPrefix(path, "/v1/reports/budget"):
		// Payroll reports show individual pay. Only people.sensitive may read them.
		return "people.sensitive"
	case strings.HasPrefix(path, "/v1/reports/") || strings.HasPrefix(path, "/v1/accounts") ||
		strings.HasPrefix(path, "/v1/parties"):
		if read {
			return "finance.read"
		}
		return "finance.create"
	case strings.HasPrefix(path, "/v1/bank") || strings.HasPrefix(path, "/v1/reconciliations"):
		if read {
			return "finance.read"
		}
		return "finance.create"

	// Payroll.
	case strings.HasPrefix(path, "/v1/pay-runs") || strings.HasPrefix(path, "/v1/payslips"):
		if read {
			// Run lines and payslips show individual pay amounts.
			return "people.sensitive"
		}
		switch {
		case strings.Contains(path, "/approve"):
			return "payroll.approve"
		case strings.HasSuffix(path, "/post"), strings.HasSuffix(path, "/void"),
			strings.Contains(path, "/payment-batch"), strings.Contains(path, "/payment-confirmations"),
			strings.Contains(path, "/payment-failures"):
			return "payroll.pay"
		default:
			return "payroll.prepare"
		}
	case strings.HasPrefix(path, "/v1/pay-groups"), strings.HasPrefix(path, "/v1/pay-cycles"),
		strings.HasPrefix(path, "/v1/payroll/inputs"), strings.HasPrefix(path, "/v1/payroll/permits"),
		strings.HasPrefix(path, "/v1/payroll/employments"), strings.HasPrefix(path, "/v1/payroll/component-overrides"),
		strings.HasPrefix(path, "/v1/payroll/components"), strings.HasPrefix(path, "/v1/payroll/compensation"),
		strings.HasPrefix(path, "/v1/payroll/attributes"), strings.HasPrefix(path, "/v1/payroll/structure-targets"),
		strings.HasPrefix(path, "/v1/payroll/leave-types"), strings.HasPrefix(path, "/v1/payroll/approval-limits"),
		strings.HasPrefix(path, "/v1/payroll/retention"), strings.HasPrefix(path, "/v1/payroll/calendars"),
		strings.HasPrefix(path, "/v1/payroll/filing-prep"), strings.HasPrefix(path, "/v1/payroll/filing-status"),
		strings.HasPrefix(path, "/v1/payroll/filing-calendar"), strings.HasPrefix(path, "/v1/payroll/remittance"),
		strings.HasPrefix(path, "/v1/payroll/obligations"),
		strings.HasPrefix(path, "/v1/pension-schemes"), strings.HasPrefix(path, "/v1/pension-enrollments"),
		strings.HasPrefix(path, "/v1/employee-loans"), strings.HasPrefix(path, "/v1/statutory-leave-kinds"),
		strings.HasPrefix(path, "/v1/equity-events"):
		if read {
			return "payroll.read"
		}
		if path == "/v1/payroll/approval-limits" || strings.HasPrefix(path, "/v1/payroll/structure-targets") ||
			strings.HasPrefix(path, "/v1/payroll/leave-types") || strings.HasPrefix(path, "/v1/payroll/retention") {
			return "payroll.approve"
		}
		return "payroll.prepare"

	// Access, audit, operations.
	case path == "/v1/audit-log" || path == "/v1/audit-report.csv":
		return "audit.read"
	case strings.HasPrefix(path, "/v1/api-keys"):
		return "api_keys.manage"
	case strings.HasPrefix(path, "/v1/scim/tokens"):
		return "api_keys.manage"
	case strings.HasPrefix(path, "/v1/sso/"):
		return "api_keys.manage"
	case strings.HasPrefix(path, "/v1/packs/"):
		return "org.update"
	case strings.HasPrefix(path, "/v1/ops/"):
		return "org.update"
	case path == "/v1/module-permissions":
		if read {
			return "members.read"
		}
		return "roles.manage"
	case path == "/v1/outbox/pending":
		return "org.update"
	case strings.HasPrefix(path, "/v1/exports/employees"):
		return "people.read"
	case strings.HasPrefix(path, "/v1/doc-templates"):
		if read {
			return "people.read"
		}
		return "people.manage"

	// Agents.
	case strings.HasPrefix(path, "/v1/agent/"):
		if read {
			return "agents.use"
		}
		return "agents.actions"

	// Employee self-service reads stay open to active members.
	case strings.HasPrefix(path, "/v1/me/"):
		return ""
	}
	return ""
}
