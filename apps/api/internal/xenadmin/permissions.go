package xenadmin

// Permission is one granular internal capability. The catalog is code so new
// permissions cannot be invented from the database by accident.
type Permission struct {
	Key   string `json:"key"`
	Group string `json:"group"`
	Label string `json:"label"`
}

var PermissionCatalog = []Permission{
	{"company.read", "Company", "View company overview"},
	{"staff.read", "People", "View staff records"},
	{"staff.manage", "People", "Create and edit staff"},
	{"staff.compensation", "People", "View and edit compensation"},
	{"hr.read", "People", "View leave, attendance, policies and documents"},
	{"hr.manage", "People", "Manage leave, attendance, policies and documents"},
	{"work.read", "Work", "View internal tasks and projects"},
	{"work.manage", "Work", "Create and edit tasks and projects"},
	{"work.approve", "Work", "Approve leave and work requests"},
	{"roles.manage", "Access", "Create and edit roles and permissions"},
	{"staff.roles.manage", "Access", "Assign staff roles and status"},
	{"access.grants.manage", "Access", "Grant or revoke temporary access"},
	{"security.read", "Security", "View security events and sessions"},
	{"security.manage", "Security", "Revoke sessions and manage security"},
	{"audit.read", "Security", "View audit logs"},
	{"audit.verify", "Security", "Verify audit log integrity"},
	{"customers.read", "Customers", "View organizations"},
	{"customers.manage", "Customers", "Edit organizations and entitlements"},
	{"customers.sensitive", "Customers", "Access sensitive customer records"},
	{"users.read", "Customers", "View customer users"},
	{"users.manage", "Customers", "Manage customer users"},
	{"users.sessions.revoke", "Customers", "Revoke customer sessions"},
	{"billing.read", "Billing", "View plans, subscriptions and billing"},
	{"billing.manage", "Billing", "Manage plans, subscriptions and invoices"},
	{"billing.refund", "Billing", "Request refunds"},
	{"billing.approve", "Billing", "Approve billing operations"},
	{"finance.read", "Finance", "View internal company finance"},
	{"finance.manage", "Finance", "Manage internal expenses and budgets"},
	{"finance.approve", "Finance", "Approve internal expenses"},
	{"support.read", "Support", "View support tickets"},
	{"support.read.all", "Support", "View all support tickets"},
	{"support.conversations.read", "Support", "Read customer conversations"},
	{"support.manage", "Support", "Manage tickets and replies"},
	{"support.escalate", "Support", "Escalate tickets"},
	{"success.read", "Success", "View customer success records"},
	{"success.manage", "Success", "Manage customer success"},
	{"ai.read", "AI", "View AI operations"},
	{"ai.manage", "AI", "Manage providers, models and agents"},
	{"ai.secrets.manage", "AI", "Set provider credentials"},
	{"ai.policies.manage", "AI", "Manage AI governance policies"},
	{"platform.read", "Platform", "View platform configuration"},
	{"platform.manage", "Platform", "Manage platform configuration"},
	{"platform.publish", "Platform", "Publish announcements and communications"},
	{"ops.read", "Engineering", "View services, deployments and incidents"},
	{"ops.manage", "Engineering", "Manage services, deployments and incidents"},
	{"growth.read", "Growth", "View marketing and growth"},
	{"growth.manage", "Growth", "Manage campaigns and leads"},
	{"comms.read", "Communications", "View communications"},
	{"comms.manage", "Communications", "Create and publish communications"},
	{"analytics.read", "Analytics", "View analytics"},
	{"analytics.export", "Analytics", "Export analytics"},
	{"approvals.read", "Governance", "View approvals"},
	{"approvals.decide", "Governance", "Approve or reject requests"},
	{"approvals.policy.manage", "Governance", "Configure approval policies"},
	{"assistant.use", "AI", "Use internal operations assistant"},
	{"settings.manage", "Settings", "Manage internal company settings"},
	{"notifications.read", "Governance", "View own notifications"},
}

func allPermissionKeys() []string {
	out := make([]string, 0, len(PermissionCatalog))
	for _, p := range PermissionCatalog {
		out = append(out, p.Key)
	}
	return out
}

func validPermission(k string) bool {
	for _, p := range PermissionCatalog {
		if p.Key == k {
			return true
		}
	}
	return false
}

type roleSeed struct {
	Key         string
	Name        string
	Description string
	Parent      string
	Rank        int
	Permissions []string
}

var defaultRoles = []roleSeed{
	{"owner", "Owner", "Company owner. Full access to Xen Admin.", "", 100, allPermissionKeys()},
	{"super_admin", "Super Administrator", "Runs the platform and staff access.", "", 90, []string{
		"company.read", "staff.read", "staff.manage", "staff.compensation", "hr.read", "hr.manage", "work.read", "work.manage", "work.approve",
		"roles.manage", "staff.roles.manage", "access.grants.manage", "security.read", "security.manage", "audit.read", "audit.verify",
		"customers.read", "customers.manage", "customers.sensitive", "users.read", "users.manage", "users.sessions.revoke",
		"billing.read", "billing.manage", "billing.refund", "billing.approve", "finance.read", "finance.manage", "finance.approve",
		"support.read", "support.read.all", "support.conversations.read", "support.manage", "support.escalate", "success.read", "success.manage",
		"ai.read", "ai.manage", "ai.secrets.manage", "ai.policies.manage", "platform.read", "platform.manage", "platform.publish",
		"ops.read", "ops.manage", "growth.read", "growth.manage", "comms.read", "comms.manage", "analytics.read", "analytics.export",
		"approvals.read", "approvals.decide", "approvals.policy.manage", "assistant.use", "settings.manage", "notifications.read",
	}},
	{"executive", "Executive", "Reads company and platform performance and approves sensitive work.", "", 80, []string{
		"company.read", "staff.read", "hr.read", "work.read", "work.approve", "security.read", "audit.read", "customers.read", "users.read",
		"billing.read", "billing.approve", "finance.read", "finance.approve", "support.read", "support.read.all", "success.read",
		"ai.read", "platform.read", "ops.read", "growth.read", "comms.read", "analytics.read", "analytics.export", "approvals.read",
		"approvals.decide", "assistant.use", "notifications.read",
	}},
	{"department_admin", "Department Administrator", "Manages staff and work in their department.", "", 60, []string{
		"company.read", "staff.read", "work.read", "work.manage", "work.approve", "hr.read", "hr.manage", "support.read", "notifications.read",
	}},
	{"manager", "Manager", "Leads a team and manages its work.", "", 50, []string{
		"company.read", "staff.read", "work.read", "work.manage", "work.approve", "hr.read", "support.read", "notifications.read",
	}},
	{"finance_officer", "Finance Officer", "Manages billing and internal finance.", "", 60, []string{
		"company.read", "customers.read", "billing.read", "billing.manage", "billing.refund", "finance.read", "finance.manage",
		"analytics.read", "analytics.export", "approvals.read", "notifications.read",
	}},
	{"support_agent", "Support Agent", "Handles customer support tickets.", "", 40, []string{
		"customers.read", "users.read", "support.read", "support.manage", "success.read", "notifications.read",
	}},
	{"engineer", "Engineer", "Builds and operates services.", "", 40, []string{
		"ops.read", "ops.manage", "ai.read", "platform.read", "analytics.read", "notifications.read",
	}},
	{"security_admin", "Security Administrator", "Manages security, access review and audit.", "", 70, []string{
		"company.read", "staff.read", "security.read", "security.manage", "audit.read", "audit.verify", "roles.manage", "staff.roles.manage",
		"access.grants.manage", "approvals.read", "approvals.policy.manage", "settings.manage", "notifications.read",
	}},
	{"general_staff", "General Staff", "Basic internal access.", "", 10, []string{
		"company.read", "work.read", "work.manage", "hr.read", "notifications.read",
	}},
}

type ResourceDef struct {
	Name         string
	Label        string
	Group        string
	Table        string
	PK           string
	PKType       string
	ReadPerm     string
	WritePerm    string
	DeletePerm   string
	SearchCols   []string
	OrderBy      string
	Fields       []FieldDef
	Deletable    bool
	Versioned    bool
	ScopeTickets bool
	Special      string
}

type FieldDef struct {
	Name      string   `json:"name"`
	Label     string   `json:"label"`
	Type      string   `json:"type"`
	Required  bool     `json:"required"`
	Options   []string `json:"options,omitempty"`
	Ref       string   `json:"ref,omitempty"`
	RefLabel  string   `json:"ref_label,omitempty"`
	Help      string   `json:"help,omitempty"`
	ReadOnly  bool     `json:"read_only,omitempty"`
	HideList  bool     `json:"hide_list,omitempty"`
	Sensitive bool     `json:"sensitive,omitempty"`
}

func f(name, label, typ string, req bool, opts ...string) FieldDef {
	return FieldDef{Name: name, Label: label, Type: typ, Required: req, Options: opts}
}
func rel(name, label, ref, refLabel string, req bool) FieldDef {
	return FieldDef{Name: name, Label: label, Type: "reference", Required: req, Ref: ref, RefLabel: refLabel}
}

const (
	permCompaniesRead = "customers.read"
)

func ticketsScope() []string { return nil }

var Resources = []ResourceDef{
	// People and HR
	{Name: "departments", Label: "Departments", Group: "staff", Table: "departments", PK: "id", PKType: "uuid", ReadPerm: "staff.read", WritePerm: "staff.manage", DeletePerm: "staff.manage", SearchCols: []string{"name", "code"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("code", "Code", "text", false), f("description", "Description", "textarea", false),
		rel("parent_id", "Parent department", "departments", "name", false), rel("head_id", "Department head", "staff", "name", false), f("active", "Active", "checkbox", false),
	}},
	{Name: "teams", Label: "Teams", Group: "staff", Table: "teams", PK: "id", PKType: "uuid", ReadPerm: "staff.read", WritePerm: "staff.manage", DeletePerm: "staff.manage", SearchCols: []string{"name", "code"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("code", "Code", "text", false), rel("department_id", "Department", "departments", "name", false),
		rel("lead_id", "Team lead", "staff", "name", false), f("description", "Description", "textarea", false), f("active", "Active", "checkbox", false),
	}},
	{Name: "positions", Label: "Positions", Group: "staff", Table: "positions", PK: "id", PKType: "uuid", ReadPerm: "staff.read", WritePerm: "staff.manage", DeletePerm: "staff.manage", SearchCols: []string{"title", "level"}, OrderBy: "title", Deletable: true, Fields: []FieldDef{
		f("title", "Title", "text", true), rel("department_id", "Department", "departments", "name", false), f("level", "Level", "text", false), f("description", "Responsibilities", "textarea", false), f("active", "Active", "checkbox", false),
	}},
	{Name: "staff_documents", Label: "Staff documents", Group: "staff", Table: "staff_documents", PK: "id", PKType: "uuid", ReadPerm: "hr.read", WritePerm: "hr.manage", DeletePerm: "hr.manage", SearchCols: []string{"title", "kind", "reference"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("staff_id", "Staff member", "staff", "name", true), f("title", "Title", "text", true), f("kind", "Type", "select", false, "contract", "identity", "policy_ack", "certificate", "document"),
		f("reference", "Reference", "text", false), f("status", "Status", "select", false, "active", "expired", "archived"), f("expires_at", "Expires", "date", false), f("notes", "Notes", "textarea", false),
	}},
	{Name: "leave_requests", Label: "Leave requests", Group: "staff", Table: "leave_requests", PK: "id", PKType: "uuid", ReadPerm: "hr.read", WritePerm: "hr.manage", DeletePerm: "hr.manage", SearchCols: []string{"kind", "reason"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("staff_id", "Staff member", "staff", "name", true), f("kind", "Type", "select", true, "annual", "sick", "unpaid", "parental", "other"),
		f("start_date", "Start", "date", true), f("end_date", "End", "date", true), f("days", "Days", "number", false), f("reason", "Reason", "textarea", false),
		f("status", "Status", "select", false, "pending", "approved", "rejected", "cancelled"), f("decision_note", "Decision note", "textarea", false),
	}},
	{Name: "attendance_records", Label: "Attendance", Group: "staff", Table: "attendance_records", PK: "id", PKType: "uuid", ReadPerm: "hr.read", WritePerm: "hr.manage", DeletePerm: "hr.manage", SearchCols: []string{"note"}, OrderBy: "work_date desc", Deletable: true, Fields: []FieldDef{
		rel("staff_id", "Staff member", "staff", "name", true), f("work_date", "Date", "date", true), f("status", "Status", "select", true, "present", "remote", "leave", "absent"),
		f("hours", "Hours", "number", false), f("note", "Note", "text", false),
	}},
	{Name: "policies", Label: "Policies", Group: "staff", Table: "policies", PK: "id", PKType: "uuid", ReadPerm: "hr.read", WritePerm: "hr.manage", DeletePerm: "hr.manage", SearchCols: []string{"title", "category", "body"}, OrderBy: "updated_at desc", Deletable: true, Fields: []FieldDef{
		f("title", "Title", "text", true), f("category", "Category", "select", false, "general", "hr", "security", "finance", "operations", "conduct"),
		f("body", "Policy text", "textarea", true), f("version", "Version", "number", false), f("status", "Status", "select", false, "draft", "published", "archived"),
	}},
	{Name: "compensation", Label: "Compensation", Group: "staff", Table: "compensation", PK: "id", PKType: "uuid", ReadPerm: "staff.compensation", WritePerm: "staff.compensation", DeletePerm: "staff.compensation", SearchCols: []string{"notes"}, OrderBy: "effective_date desc", Deletable: true, Special: "sensitive", Fields: []FieldDef{
		rel("staff_id", "Staff member", "staff", "name", true), f("base_cents", "Base amount (cents)", "money", true), f("currency", "Currency", "text", false),
		f("pay_frequency", "Frequency", "select", false, "monthly", "annual", "hourly"), f("effective_date", "Effective date", "date", false), f("notes", "Notes", "textarea", false),
	}},
	// Work
	{Name: "projects", Label: "Projects", Group: "work", Table: "projects", PK: "id", PKType: "uuid", ReadPerm: "work.read", WritePerm: "work.manage", DeletePerm: "work.manage", SearchCols: []string{"name", "code", "description"}, OrderBy: "updated_at desc", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("code", "Code", "text", false), f("description", "Description", "textarea", false),
		rel("owner_id", "Owner", "staff", "name", false), rel("department_id", "Department", "departments", "name", false),
		f("status", "Status", "select", false, "planning", "active", "on_hold", "done", "cancelled"), f("start_date", "Start date", "date", false),
		f("target_date", "Target date", "date", false), f("budget_cents", "Budget (cents)", "money", false),
	}},
	{Name: "tasks", Label: "Tasks", Group: "work", Table: "tasks", PK: "id", PKType: "uuid", ReadPerm: "work.read", WritePerm: "work.manage", DeletePerm: "work.manage", SearchCols: []string{"title", "description"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		f("title", "Title", "text", true), f("description", "Description", "textarea", false), rel("project_id", "Project", "projects", "name", false),
		rel("department_id", "Department", "departments", "name", false), rel("team_id", "Team", "teams", "name", false),
		rel("assignee_id", "Assignee", "staff", "name", false), f("status", "Status", "select", false, "todo", "in_progress", "blocked", "done", "cancelled"),
		f("priority", "Priority", "select", false, "low", "normal", "high", "urgent"), f("due_date", "Due date", "date", false),
	}},
	{Name: "task_comments", Label: "Task comments", Group: "work", Table: "task_comments", PK: "id", PKType: "uuid", ReadPerm: "work.read", WritePerm: "work.manage", DeletePerm: "work.manage", SearchCols: []string{"body"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("task_id", "Task", "tasks", "title", true), f("body", "Comment", "textarea", true),
	}},
	// Customers / users
	{Name: "org_notes", Label: "Organization notes", Group: "customers", Table: "org_notes", PK: "id", PKType: "uuid", ReadPerm: "customers.read", WritePerm: "customers.manage", DeletePerm: "customers.manage", SearchCols: []string{"body", "kind"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("tenant_id", "Organization", "organizations", "name", true), f("kind", "Type", "select", false, "note", "support", "intervention", "success"), f("body", "Note", "textarea", true),
	}},
	{Name: "onboarding_events", Label: "Onboarding history", Group: "customers", Table: "onboarding_events", PK: "id", PKType: "uuid", ReadPerm: "customers.read", WritePerm: "customers.manage", DeletePerm: "customers.manage", SearchCols: []string{"stage", "status", "note"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("tenant_id", "Organization", "organizations", "name", true), f("stage", "Stage", "text", true), f("status", "Status", "select", false, "pending", "in_progress", "done", "blocked"), f("note", "Note", "textarea", false),
	}},
	{Name: "org_entitlements", Label: "Entitlements", Group: "customers", Table: "org_entitlements", PK: "id", PKType: "uuid", ReadPerm: "customers.read", WritePerm: "customers.manage", DeletePerm: "customers.manage", SearchCols: []string{"feature_key", "source"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("tenant_id", "Organization", "organizations", "name", true), f("feature_key", "Feature key", "text", true), f("enabled", "Enabled", "checkbox", false),
		f("source", "Source", "select", false, "manual", "subscription", "promotion"), f("expires_at", "Expires at", "datetime", false), f("limit_value", "Limit (JSON)", "json", false),
	}},
	// Billing
	{Name: "plans", Label: "Plans", Group: "billing", Table: "plans", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "billing.manage", DeletePerm: "billing.manage", SearchCols: []string{"code", "name", "description"}, OrderBy: "price_cents asc", Deletable: true, Fields: []FieldDef{
		f("code", "Code", "text", true), f("name", "Name", "text", true), f("description", "Description", "textarea", false),
		f("price_cents", "Price (cents)", "money", true), f("currency", "Currency", "text", false), f("billing_interval", "Interval", "select", true, "month", "year"),
		f("trial_days", "Trial days", "number", false), f("features", "Features (JSON array)", "json", false), f("limits", "Limits (JSON)", "json", false), f("active", "Active", "checkbox", false),
	}},
	{Name: "subscriptions", Label: "Subscriptions", Group: "billing", Table: "subscriptions", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "billing.manage", DeletePerm: "", SearchCols: []string{"status", "cancel_reason"}, OrderBy: "created_at desc", Deletable: false, Fields: []FieldDef{
		rel("tenant_id", "Organization", "organizations", "name", true), rel("plan_id", "Plan", "plans", "name", true), f("status", "Status", "select", false, "trialing", "active", "past_due", "paused", "cancelled"),
		f("quantity", "Quantity", "number", false), f("trial_ends_at", "Trial ends", "datetime", false), f("current_period_end", "Period ends", "datetime", false),
		f("cancelled_at", "Cancelled at", "datetime", false, ""), f("cancel_reason", "Cancel reason", "text", false),
	}},
	{Name: "subscription_events", Label: "Subscription history", Group: "billing", Table: "subscription_events", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "", DeletePerm: "", SearchCols: []string{"kind", "note"}, OrderBy: "created_at desc", Fields: []FieldDef{
		rel("subscription_id", "Subscription", "subscriptions", "id", false), f("kind", "Event", "text", true), f("from_plan_id", "From plan", "text", false),
		f("to_plan_id", "To plan", "text", false), f("amount_cents", "Amount (cents)", "money", false), f("note", "Note", "textarea", false),
	}},
	{Name: "invoices", Label: "Invoices", Group: "billing", Table: "invoices", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "billing.manage", DeletePerm: "", SearchCols: []string{"number", "status", "notes"}, OrderBy: "created_at desc", Fields: []FieldDef{
		f("number", "Number", "text", false), rel("tenant_id", "Organization", "organizations", "name", true), rel("subscription_id", "Subscription", "subscriptions", "id", false),
		f("issue_date", "Issue date", "date", false), f("due_date", "Due date", "date", false), f("currency", "Currency", "text", false),
		f("subtotal_cents", "Subtotal (cents)", "money", false), f("tax_cents", "Tax (cents)", "money", false), f("total_cents", "Total (cents)", "money", true),
		f("amount_paid_cents", "Paid (cents)", "money", false), f("status", "Status", "select", false, "draft", "open", "paid", "void", "uncollectible"), f("notes", "Notes", "textarea", false),
	}},
	{Name: "invoice_lines", Label: "Invoice lines", Group: "billing", Table: "invoice_lines", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "billing.manage", DeletePerm: "billing.manage", SearchCols: []string{"description"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("invoice_id", "Invoice", "invoices", "number", true), f("description", "Description", "text", true), f("quantity", "Quantity", "number", false),
		f("unit_cents", "Unit price (cents)", "money", false), f("amount_cents", "Amount (cents)", "money", true),
	}},
	{Name: "payments", Label: "Payments", Group: "billing", Table: "payments", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "", DeletePerm: "", SearchCols: []string{"reference", "provider_ref", "failure_reason"}, OrderBy: "created_at desc", Fields: []FieldDef{
		f("reference", "Reference", "text", false), rel("invoice_id", "Invoice", "invoices", "number", false), rel("tenant_id", "Organization", "organizations", "name", true),
		f("amount_cents", "Amount (cents)", "money", true), f("currency", "Currency", "text", false), f("method", "Method", "select", false, "card", "bank", "cash", "credit"),
		f("provider_ref", "Provider reference", "text", false), f("status", "Status", "select", false, "pending", "succeeded", "failed", "refunded", "partially_refunded"),
		f("paid_at", "Paid at", "datetime", false), f("failure_reason", "Failure reason", "text", false),
	}},
	{Name: "refunds", Label: "Refunds", Group: "billing", Table: "refunds", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "", DeletePerm: "", SearchCols: []string{"reason", "status"}, OrderBy: "created_at desc", Fields: []FieldDef{
		rel("payment_id", "Payment", "payments", "reference", true), rel("tenant_id", "Organization", "organizations", "name", false),
		f("amount_cents", "Amount (cents)", "money", true), f("reason", "Reason", "textarea", false), f("status", "Status", "text", false),
		f("decided_at", "Decided at", "datetime", false),
	}},
	{Name: "credits", Label: "Credits", Group: "billing", Table: "credits", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "billing.manage", DeletePerm: "billing.manage", SearchCols: []string{"reason"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("tenant_id", "Organization", "organizations", "name", true), f("amount_cents", "Amount (cents)", "money", true), f("remaining_cents", "Remaining (cents)", "money", true),
		f("currency", "Currency", "text", false), f("reason", "Reason", "textarea", false), f("expires_at", "Expires", "date", false),
	}},
	{Name: "discounts", Label: "Discounts and promo codes", Group: "billing", Table: "discounts", PK: "id", PKType: "uuid", ReadPerm: "billing.read", WritePerm: "billing.manage", DeletePerm: "billing.manage", SearchCols: []string{"code", "description"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		f("code", "Code", "text", true), f("description", "Description", "text", false), f("kind", "Type", "select", true, "percent", "fixed"),
		f("percent_off", "Percent off", "number", false), f("amount_off_cents", "Amount off (cents)", "money", false), f("currency", "Currency", "text", false),
		f("max_redemptions", "Max redemptions (0 = unlimited)", "number", false), f("redemptions", "Redeemed", "number", false),
		f("active", "Active", "checkbox", false), f("starts_at", "Starts", "datetime", false), f("ends_at", "Ends", "datetime", false),
	}},
	// Finance
	{Name: "expenses", Label: "Expenses", Group: "finance", Table: "expenses", PK: "id", PKType: "uuid", ReadPerm: "finance.read", WritePerm: "finance.manage", DeletePerm: "finance.manage", SearchCols: []string{"title", "vendor", "category", "notes"}, OrderBy: "expense_date desc", Deletable: true, Fields: []FieldDef{
		f("title", "Title", "text", true), f("category", "Category", "select", false, "operations", "payroll", "software", "marketing", "legal", "travel", "other"),
		f("vendor", "Vendor", "text", false), f("amount_cents", "Amount (cents)", "money", true), f("currency", "Currency", "text", false),
		f("expense_date", "Date", "date", true), f("status", "Status", "select", false, "pending", "approved", "rejected", "paid"), f("notes", "Notes", "textarea", false),
	}},
	{Name: "budgets", Label: "Budgets", Group: "finance", Table: "budgets", PK: "id", PKType: "uuid", ReadPerm: "finance.read", WritePerm: "finance.manage", DeletePerm: "finance.manage", SearchCols: []string{"name", "category", "notes"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("category", "Category", "text", false), f("period", "Period", "select", false, "monthly", "quarterly", "annual"),
		f("amount_cents", "Amount (cents)", "money", true), f("currency", "Currency", "text", false), f("starts_on", "Starts", "date", false), f("ends_on", "Ends", "date", false), f("notes", "Notes", "textarea", false),
	}},
	// Support
	{Name: "tickets", Label: "Tickets", Group: "support", Table: "tickets", PK: "id", PKType: "uuid", ReadPerm: "support.read", WritePerm: "support.manage", DeletePerm: "", SearchCols: []string{"number", "subject", "requester_name", "requester_email", "description"}, OrderBy: "created_at desc", ScopeTickets: true, Fields: []FieldDef{
		rel("tenant_id", "Organization", "organizations", "name", false), f("requester_name", "Requester", "text", false), f("requester_email", "Requester email", "email", false),
		f("subject", "Subject", "text", true), f("description", "Description", "textarea", false), f("category", "Category", "select", false, "general", "billing", "technical", "account", "security", "feature"),
		f("priority", "Priority", "select", false, "low", "normal", "high", "urgent"), f("status", "Status", "select", false, "open", "pending", "in_progress", "resolved", "closed"),
		f("channel", "Channel", "select", false, "email", "in_app", "phone"), rel("assignee_id", "Assignee", "staff", "name", false),
		rel("team_id", "Team", "teams", "name", false), rel("department_id", "Department", "departments", "name", false), f("escalated", "Escalated", "checkbox", false),
		f("escalation_reason", "Escalation reason", "text", false), f("sla_due_at", "SLA due", "datetime", false), f("resolved_at", "Resolved at", "datetime", false),
	}},
	{Name: "ticket_messages", Label: "Ticket messages", Group: "support", Table: "ticket_messages", PK: "id", PKType: "uuid", ReadPerm: "support.read", WritePerm: "", DeletePerm: "", SearchCols: []string{"body", "author_name"}, OrderBy: "created_at asc", Fields: []FieldDef{
		rel("ticket_id", "Ticket", "tickets", "number", true), f("author_type", "Author type", "select", false, "staff", "customer", "system"),
		f("author_name", "Author", "text", false), f("body", "Message", "textarea", true), f("internal", "Internal note", "checkbox", false),
	}},
	{Name: "success_tasks", Label: "Success tasks", Group: "success", Table: "success_tasks", PK: "id", PKType: "uuid", ReadPerm: "success.read", WritePerm: "success.manage", DeletePerm: "success.manage", SearchCols: []string{"title", "description", "kind"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("tenant_id", "Organization", "organizations", "name", true), f("title", "Title", "text", true), f("description", "Description", "textarea", false),
		f("kind", "Type", "select", false, "onboarding", "checkin", "renewal", "health", "other"), rel("assignee_id", "Assignee", "staff", "name", false),
		f("due_date", "Due date", "date", false), f("status", "Status", "select", false, "open", "done", "blocked", "cancelled"), f("priority", "Priority", "select", false, "low", "normal", "high"),
	}},
	{Name: "feedback", Label: "Customer feedback", Group: "success", Table: "feedback", PK: "id", PKType: "uuid", ReadPerm: "success.read", WritePerm: "success.manage", DeletePerm: "success.manage", SearchCols: []string{"submitted_by_name", "submitted_by_email", "body", "kind"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("tenant_id", "Organization", "organizations", "name", false), f("submitted_by_name", "Submitted by", "text", false), f("submitted_by_email", "Email", "email", false),
		f("kind", "Type", "select", false, "general", "nps", "feature_request", "bug", "complaint"), f("score", "Score", "number", false), f("body", "Feedback", "textarea", true),
		f("status", "Status", "select", false, "new", "reviewed", "actioned", "closed"),
	}},
	// AI
	{Name: "ai_providers", Label: "AI providers", Group: "ai", Table: "ai_providers", PK: "id", PKType: "uuid", ReadPerm: "ai.read", WritePerm: "ai.manage", DeletePerm: "ai.manage", SearchCols: []string{"name", "kind", "base_url"}, OrderBy: "priority asc", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("kind", "Provider type", "select", true, "anthropic", "openai", "google", "deepseek", "other"), f("base_url", "Base URL", "text", false),
		f("priority", "Priority", "number", false), f("status", "Status", "select", false, "active", "disabled"), f("key_last4", "Key ending", "text", false),
		f("notes", "Notes", "textarea", false),
	}},
	{Name: "ai_models", Label: "Models", Group: "ai", Table: "ai_models", PK: "id", PKType: "uuid", ReadPerm: "ai.read", WritePerm: "ai.manage", DeletePerm: "ai.manage", SearchCols: []string{"name", "model_key"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		rel("provider_id", "Provider", "ai_providers", "name", true), f("name", "Name", "text", true), f("model_key", "Model key", "text", true),
		f("context_window", "Context window", "number", false), f("input_cost_per_million_cents", "Input cost / 1M tokens (cents)", "money", false),
		f("output_cost_per_million_cents", "Output cost / 1M tokens (cents)", "money", false), f("status", "Status", "select", false, "available", "deprecated", "disabled"), f("is_default", "Default model", "checkbox", false),
	}},
	{Name: "agents", Label: "Agents", Group: "ai", Table: "agents", PK: "id", PKType: "uuid", ReadPerm: "ai.read", WritePerm: "ai.manage", DeletePerm: "ai.manage", SearchCols: []string{"key", "name", "description"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		f("key", "Key", "text", true), f("name", "Name", "text", true), f("description", "Description", "textarea", false),
		f("capabilities", "Capabilities", "tags", false), f("permissions", "Permissions", "tags", false), f("tool_access", "Tool access", "tags", false),
		f("config", "Configuration (JSON)", "json", false), f("status", "Status", "select", false, "draft", "active", "paused", "retired"), f("current_version", "Current version", "number", false),
	}},
	{Name: "agent_versions", Label: "Agent versions", Group: "ai", Table: "agent_versions", PK: "id", PKType: "uuid", ReadPerm: "ai.read", WritePerm: "ai.manage", DeletePerm: "ai.manage", SearchCols: []string{"change_note"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("agent_id", "Agent", "agents", "name", true), f("version", "Version", "number", true), f("config", "Configuration (JSON)", "json", false), f("change_note", "Change note", "textarea", false),
	}},
	{Name: "agent_executions", Label: "Executions", Group: "ai", Table: "agent_executions", PK: "id", PKType: "uuid", ReadPerm: "ai.read", WritePerm: "ai.manage", DeletePerm: "", SearchCols: []string{"agent_key", "feature", "error", "summary"}, OrderBy: "created_at desc", Fields: []FieldDef{
		f("agent_key", "Agent key", "text", true), rel("agent_id", "Agent", "agents", "name", false), rel("tenant_id", "Organization", "organizations", "name", false),
		f("feature", "Feature", "text", false), f("status", "Status", "select", false, "running", "success", "failed", "blocked"),
		f("input_tokens", "Input tokens", "number", false), f("output_tokens", "Output tokens", "number", false), f("cost_cents", "Cost (cents)", "money", false),
		f("duration_ms", "Duration (ms)", "number", false), f("error", "Error", "text", false), f("summary", "Summary", "textarea", false),
	}},
	{Name: "ai_usage", Label: "AI usage", Group: "ai", Table: "ai_usage", PK: "id", PKType: "uuid", ReadPerm: "ai.read", WritePerm: "ai.manage", DeletePerm: "", SearchCols: []string{"feature", "agent_key", "source"}, OrderBy: "recorded_at desc", Fields: []FieldDef{
		rel("provider_id", "Provider", "ai_providers", "name", false), rel("model_id", "Model", "ai_models", "name", false), rel("tenant_id", "Organization", "organizations", "name", false),
		f("feature", "Feature", "text", false), f("agent_key", "Agent key", "text", false), f("input_tokens", "Input tokens", "number", false), f("output_tokens", "Output tokens", "number", false),
		f("cost_cents", "Cost (cents)", "money", false), f("source", "Source", "select", false, "recorded", "assistant", "ingested"), f("recorded_at", "Recorded at", "datetime", false),
	}},
	{Name: "ai_policies", Label: "AI policies", Group: "ai", Table: "ai_policies", PK: "id", PKType: "uuid", ReadPerm: "ai.read", WritePerm: "ai.policies.manage", DeletePerm: "ai.policies.manage", SearchCols: []string{"name", "scope", "policy_type"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("scope", "Scope", "select", false, "global", "agent", "tenant"), f("policy_type", "Policy type", "select", false, "approval", "limit", "safety", "data_access"),
		f("config", "Policy configuration (JSON)", "json", false), f("enabled", "Enabled", "checkbox", false),
	}},
	// Platform
	{Name: "feature_flags", Label: "Feature flags", Group: "platform", Table: "feature_flags", PK: "key", PKType: "text", ReadPerm: "platform.read", WritePerm: "platform.manage", DeletePerm: "platform.manage", SearchCols: []string{"key", "name", "module", "description"}, OrderBy: "module, name", Deletable: true, Versioned: true, Fields: []FieldDef{
		f("key", "Key", "text", true), f("name", "Name", "text", true), f("module", "Module", "text", false), f("description", "Description", "textarea", false),
		f("enabled", "Enabled", "checkbox", false), f("rollout_percent", "Rollout percent", "number", false), f("target_plans", "Target plan codes", "tags", false),
	}},
	{Name: "platform_settings", Label: "Platform settings", Group: "platform", Table: "platform_settings", PK: "key", PKType: "text", ReadPerm: "platform.read", WritePerm: "platform.manage", DeletePerm: "platform.manage", SearchCols: []string{"key", "category", "label", "description"}, OrderBy: "category, key", Deletable: true, Versioned: true, Fields: []FieldDef{
		f("key", "Key", "text", true), f("category", "Category", "text", false), f("label", "Label", "text", false), f("description", "Description", "textarea", false), f("value", "Value (JSON)", "json", true),
	}},
	{Name: "localization_items", Label: "Countries, currencies and languages", Group: "platform", Table: "localization_items", PK: "id", PKType: "uuid", ReadPerm: "platform.read", WritePerm: "platform.manage", DeletePerm: "platform.manage", SearchCols: []string{"code", "name", "kind"}, OrderBy: "kind, name", Deletable: true, Fields: []FieldDef{
		f("kind", "Type", "select", true, "country", "currency", "language"), f("code", "Code", "text", true), f("name", "Name", "text", true), f("enabled", "Enabled", "checkbox", false), f("metadata", "Metadata (JSON)", "json", false),
	}},
	{Name: "integrations", Label: "Integrations", Group: "platform", Table: "integrations", PK: "id", PKType: "uuid", ReadPerm: "platform.read", WritePerm: "platform.manage", DeletePerm: "platform.manage", SearchCols: []string{"name", "kind", "endpoint"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("kind", "Type", "select", false, "api", "email", "payments", "identity", "ai", "webhook", "other"), f("endpoint", "Endpoint URL", "text", false),
		f("config", "Configuration (JSON)", "json", false), f("status", "Status", "select", false, "connected", "error", "disabled"), f("last_error", "Last error", "text", false),
	}},
	{Name: "notification_templates", Label: "Notification templates", Group: "platform", Table: "notification_templates", PK: "id", PKType: "uuid", ReadPerm: "comms.read", WritePerm: "comms.manage", DeletePerm: "comms.manage", SearchCols: []string{"key", "name", "subject", "body"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		f("key", "Key", "text", true), f("name", "Name", "text", true), f("channel", "Channel", "select", false, "email", "in_app", "both"), f("subject", "Subject", "text", false),
		f("body", "Body", "textarea", true), f("description", "Description", "text", false), f("active", "Active", "checkbox", false),
	}},
	{Name: "announcements", Label: "Announcements", Group: "platform", Table: "announcements", PK: "id", PKType: "uuid", ReadPerm: "comms.read", WritePerm: "comms.manage", DeletePerm: "comms.manage", SearchCols: []string{"title", "body", "audience"}, OrderBy: "created_at desc", Deletable: true, Versioned: true, Fields: []FieldDef{
		f("title", "Title", "text", true), f("body", "Body", "textarea", true), f("audience", "Audience", "select", false, "all", "staff", "customers", "plan", "organization"),
		f("audience_value", "Audience value", "text", false), f("channel", "Channel", "select", false, "in_app", "email", "both"),
		f("status", "Status", "select", false, "draft", "scheduled", "published", "archived"), f("publish_at", "Publish at", "datetime", false), f("expires_at", "Expires at", "datetime", false),
	}},
	{Name: "communications", Label: "Communication history", Group: "platform", Table: "communications", PK: "id", PKType: "uuid", ReadPerm: "comms.read", WritePerm: "", DeletePerm: "", SearchCols: []string{"subject", "kind", "target_type", "target_value"}, OrderBy: "created_at desc", Fields: []FieldDef{
		f("kind", "Type", "text", false), f("subject", "Subject", "text", true), f("body", "Body", "textarea", false), f("target_type", "Target", "text", false),
		f("target_value", "Target value", "text", false), f("status", "Status", "text", false), f("sent_count", "Sent", "number", false), f("failed_count", "Failed", "number", false),
	}},
	// Ops
	{Name: "services", Label: "Services", Group: "ops", Table: "services", PK: "id", PKType: "uuid", ReadPerm: "ops.read", WritePerm: "ops.manage", DeletePerm: "ops.manage", SearchCols: []string{"name", "kind", "environment", "endpoint"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("kind", "Kind", "select", false, "api", "web", "agent", "database", "worker", "storage"), f("endpoint", "Health URL", "text", false),
		f("environment", "Environment", "select", false, "production", "staging", "development"), f("version", "Version", "text", false),
		f("status", "Status", "select", false, "operational", "degraded", "down", "maintenance", "unknown"), f("last_checked_at", "Last checked", "datetime", false),
		f("last_error", "Last error", "text", false), f("metadata", "Metadata (JSON)", "json", false),
	}},
	{Name: "deployments", Label: "Deployments", Group: "ops", Table: "deployments", PK: "id", PKType: "uuid", ReadPerm: "ops.read", WritePerm: "ops.manage", DeletePerm: "ops.manage", SearchCols: []string{"service_name", "version", "environment", "commit_ref", "notes"}, OrderBy: "deployed_at desc", Deletable: true, Fields: []FieldDef{
		rel("service_id", "Service", "services", "name", false), f("service_name", "Service name", "text", true), f("version", "Version", "text", true),
		f("environment", "Environment", "select", false, "production", "staging", "development"), f("status", "Status", "select", false, "deployed", "rolled_back", "failed", "in_progress"),
		f("commit_ref", "Commit reference", "text", false), f("notes", "Notes", "textarea", false), f("deployed_at", "Deployed at", "datetime", false),
	}},
	{Name: "incidents", Label: "Incidents", Group: "ops", Table: "incidents", PK: "id", PKType: "uuid", ReadPerm: "ops.read", WritePerm: "ops.manage", DeletePerm: "ops.manage", SearchCols: []string{"number", "title", "description", "impact", "root_cause"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		f("number", "Number", "text", false), f("title", "Title", "text", true), f("description", "Description", "textarea", false),
		f("severity", "Severity", "select", true, "sev1", "sev2", "sev3", "sev4"), f("status", "Status", "select", false, "open", "investigating", "identified", "monitoring", "resolved"),
		rel("service_id", "Service", "services", "name", false), rel("commander_id", "Incident commander", "staff", "name", false), f("impact", "Impact", "textarea", false),
		f("root_cause", "Root cause", "textarea", false), f("resolution", "Resolution", "textarea", false), f("started_at", "Started", "datetime", false), f("resolved_at", "Resolved", "datetime", false),
	}},
	{Name: "incident_updates", Label: "Incident updates", Group: "ops", Table: "incident_updates", PK: "id", PKType: "uuid", ReadPerm: "ops.read", WritePerm: "ops.manage", DeletePerm: "ops.manage", SearchCols: []string{"body", "status"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		rel("incident_id", "Incident", "incidents", "title", true), f("status", "Status", "select", false, "open", "investigating", "identified", "monitoring", "resolved"), f("body", "Update", "textarea", true),
	}},
	// Growth
	{Name: "campaigns", Label: "Campaigns", Group: "growth", Table: "campaigns", PK: "id", PKType: "uuid", ReadPerm: "growth.read", WritePerm: "growth.manage", DeletePerm: "growth.manage", SearchCols: []string{"name", "channel", "goal", "notes"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("channel", "Channel", "select", false, "email", "social", "content", "event", "referral", "paid", "other"),
		f("status", "Status", "select", false, "planned", "active", "paused", "completed", "cancelled"), f("goal", "Goal", "text", false),
		f("budget_cents", "Budget (cents)", "money", false), f("spent_cents", "Spent (cents)", "money", false), f("starts_on", "Starts", "date", false),
		f("ends_on", "Ends", "date", false), rel("owner_id", "Owner", "staff", "name", false), f("notes", "Notes", "textarea", false),
	}},
	{Name: "leads", Label: "Leads", Group: "growth", Table: "leads", PK: "id", PKType: "uuid", ReadPerm: "growth.read", WritePerm: "growth.manage", DeletePerm: "growth.manage", SearchCols: []string{"name", "email", "organization", "source", "notes"}, OrderBy: "created_at desc", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("email", "Email", "email", false), f("organization", "Organization", "text", false),
		f("source", "Source", "select", false, "organic", "referral", "content", "event", "paid", "outbound", "partner", "other"),
		f("status", "Status", "select", false, "new", "contacted", "qualified", "converted", "lost"), rel("campaign_id", "Campaign", "campaigns", "name", false),
		rel("owner_id", "Owner", "staff", "name", false), f("notes", "Notes", "textarea", false), rel("converted_tenant_id", "Converted organization", "organizations", "name", false),
	}},
	// Security/governance
	{Name: "retention_policies", Label: "Retention policies", Group: "security", Table: "retention_policies", PK: "id", PKType: "uuid", ReadPerm: "security.read", WritePerm: "security.manage", DeletePerm: "security.manage", SearchCols: []string{"name", "data_type", "notes"}, OrderBy: "name", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("data_type", "Data type", "text", true), f("retention_days", "Retention days", "number", true),
		f("action", "Action", "select", false, "delete", "anonymize", "archive"), f("enabled", "Enabled", "checkbox", false), f("notes", "Notes", "textarea", false),
	}},
	{Name: "compliance_records", Label: "Compliance records", Group: "security", Table: "compliance_records", PK: "id", PKType: "uuid", ReadPerm: "security.read", WritePerm: "security.manage", DeletePerm: "security.manage", SearchCols: []string{"name", "framework", "evidence", "notes"}, OrderBy: "review_date asc", Deletable: true, Fields: []FieldDef{
		f("name", "Name", "text", true), f("framework", "Framework", "text", false), f("status", "Status", "select", false, "compliant", "in_progress", "gap"),
		rel("owner_id", "Owner", "staff", "name", false), f("review_date", "Review date", "date", false), f("evidence", "Evidence", "textarea", false), f("notes", "Notes", "textarea", false),
	}},
	{Name: "access_grants", Label: "Temporary access grants", Group: "security", Table: "access_grants", PK: "id", PKType: "uuid", ReadPerm: "security.read", WritePerm: "access.grants.manage", DeletePerm: "", SearchCols: []string{"permission", "reason"}, OrderBy: "created_at desc", Fields: []FieldDef{
		rel("staff_id", "Staff member", "staff", "name", true), f("permission", "Permission", "select", true), f("reason", "Reason", "textarea", true),
		f("expires_at", "Expires at", "datetime", true), f("revoked_at", "Revoked at", "datetime", false),
	}},
	{Name: "approval_policies", Label: "Approval policies", Group: "security", Table: "approval_policies", PK: "operation_type", PKType: "text", ReadPerm: "approvals.read", WritePerm: "approvals.policy.manage", DeletePerm: "", SearchCols: []string{"operation_type", "label", "notes"}, OrderBy: "operation_type", Fields: []FieldDef{
		f("operation_type", "Operation", "text", true), f("label", "Label", "text", false), f("requires_approval", "Needs approval", "checkbox", false),
		f("required_permission", "Required permission", "text", false), f("notes", "Notes", "textarea", false),
	}},
	{Name: "ai_provider_secrets", Label: "", Group: "hidden", Table: "ai_provider_secrets", PK: "provider_id", PKType: "uuid", ReadPerm: "none", WritePerm: "none", DeletePerm: "none", Fields: nil},
}
