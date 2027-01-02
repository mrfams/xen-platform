package com.xeem.mobile.data

import kotlinx.serialization.Serializable
import kotlinx.serialization.json.JsonObject

@Serializable
data class AuthOut(
    val token: String = "",
    val refresh: String = "",
    val user_id: String = "",
    val email: String = "",
    val tenant_id: String = "",
    val role: String = "",
    val expires_at: String = "",
    val mfa_required: Boolean = false,
    val mfa_challenge: String = "",
)

@Serializable
data class Org(
    val id: String = "",
    val name: String = "",
    val slug: String = "",
    val org_type: String = "",
    val country: String = "",
    val currency: String = "",
    val timezone: String = "",
    val location: String = "",
    val legal_name: String = "",
    val registration_number: String = "",
    val tax_id: String = "",
    val address: String = "",
)

@Serializable
data class MeOut(
    val user_id: String = "",
    val tenant_id: String = "",
    val role: String = "",
    val role_rank: Int = 0,
    val actor: String = "",
    val permissions: List<String> = emptyList(),
    val email: String = "",
    val name: String = "",
    val organization: Org? = null,
)

@Serializable
data class OrgMembership(
    val tenant_id: String = "",
    val name: String = "",
    val slug: String = "",
    val org_type: String = "",
    val country: String = "",
    val currency: String = "",
    val timezone: String = "",
    val role: String = "",
    val active: Boolean = false,
)

@Serializable
data class Term(
    val id: String = "",
    val kind: String = "",
    val amount_cents: Long = 0,
    val hours_per_period: String = "",
    val fte: String = "",
    val pay_frequency: String = "",
    val effective_from: String = "",
    val effective_to: String = "",
)

@Serializable
data class Employee(
    val id: String = "",
    val first_name: String = "",
    val last_name: String = "",
    val email: String = "",
    val phone: String = "",
    val job_title: String = "",
    val employee_number: String = "",
    val status: String = "",
    val start_date: String = "",
    val end_date: String = "",
    val bank_last4: String = "",
    val emergency_contact: String = "",
    val worker_type: String = "",
    val nationality: String = "",
    val second_nationality: String = "",
    val date_of_birth: String = "",
    val location: String = "",
    val terms: List<Term> = emptyList(),
) {
    val fullName: String get() = listOf(first_name, last_name).filter { it.isNotBlank() }.joinToString(" ")
}

@Serializable
data class WorkerType(
    val id: String = "",
    val code: String = "",
    val name: String = "",
    val benefits_eligible: Boolean = true,
)

@Serializable
data class DocumentView(
    val id: String = "",
    val employee_id: String = "",
    val doc_type: String = "",
    val title: String = "",
    val issuer: String = "",
    val issue_date: String = "",
    val expiry_date: String = "",
    val reference: String = "",
    val note: String = "",
    val days_to_expiry: Int? = null,
    val esign_status: String = "",
)

@Serializable
data class LeaveBalance(
    val employee_id: String = "",
    val kind: String = "",
    val year: Int = 0,
    val entitled_hundredths: Long = 0,
    val carryover_hundredths: Long = 0,
    val adjustments_hundredths: Long = 0,
    val used_hundredths: Long = 0,
    val pending_hundredths: Long = 0,
    val available_hundredths: Long = 0,
)

@Serializable
data class SelfView(
    val employee: Employee = Employee(),
    val documents: List<DocumentView> = emptyList(),
    val leave_balances: List<LeaveBalance> = emptyList(),
)

@Serializable
data class Punch(
    val id: String = "",
    val employee_id: String = "",
    val punch_in: String = "",
    val punch_out: String = "",
    val break_minutes: Long = 0,
    val work_minutes: Long = 0,
    val late_minutes: Long = 0,
)

@Serializable
data class LeaveType(
    val id: String = "",
    val code: String = "",
    val name: String = "",
    val paid_bps: Long = 0,
    val counts_worked: Boolean = false,
    val default_ent_hundredths: Long = 0,
)

@Serializable
data class LeaveRequest(
    val id: String = "",
    val employee_id: String = "",
    val kind: String = "",
    val start_date: String = "",
    val end_date: String = "",
    val status: String = "",
)

@Serializable
data class IdOut(val id: String = "")

@Serializable
data class TimesheetLine(
    val id: String = "",
    val work_date: String = "",
    val kind: String = "",
    val hours_hundredths: Int = 0,
    val source: String = "",
    val note: String = "",
)

@Serializable
data class Timesheet(
    val id: String = "",
    val employee_id: String = "",
    val employee_name: String = "",
    val period_start: String = "",
    val period_end: String = "",
    val status: String = "",
    val regular_hundredths: Int = 0,
    val overtime_hundredths: Int = 0,
    val other_hundredths: Int = 0,
    val absence_days: Int = 0,
    val worked_minutes: Int = 0,
    val rejected_reason: String = "",
    val pay_run_id: String = "",
    val lines: List<TimesheetLine> = emptyList(),
)

@Serializable
data class SelfPayslip(
    val id: String = "",
    val line_id: String = "",
    val pay_run_id: String = "",
    val label: String = "",
    val period_start: String = "",
    val period_end: String = "",
    val pay_date: String = "",
    val status: String = "",
    val body: String = "",
    val created_at: String = "",
)

@Serializable
data class Bill(
    val id: String = "",
    val number: String = "",
    val counterparty: String = "",
    val status: String = "",
    val issue_date: String = "",
    val due_date: String = "",
    val currency: String = "",
    val subtotal_cents: Long = 0,
    val tax_cents: Long = 0,
    val total_cents: Long = 0,
    val paid_cents: Long = 0,
    val remaining_cents: Long = 0,
    val journal_id: String = "",
)

@Serializable
data class ReportRow(
    val code: String = "",
    val name: String = "",
    val type: String = "",
    val debit_cents: Long = 0,
    val credit_cents: Long = 0,
    val balance_cents: Long = 0,
)

@Serializable
data class TrialBalance(
    val rows: List<ReportRow> = emptyList(),
    val total_debit_cents: Long = 0,
    val total_credit_cents: Long = 0,
    val balanced: Boolean = false,
)

@Serializable
data class VATRow(
    val box: String = "",
    val label: String = "",
    val amount_cents: Long = 0,
)

@Serializable
data class VATFiling(
    val id: String = "",
    val from: String = "",
    val to: String = "",
    val status: String = "",
    val rows: List<VATRow> = emptyList(),
    val output_cents: Long = 0,
    val input_cents: Long = 0,
    val net_cents: Long = 0,
    val reference: String = "",
    val note: String = "",
    val filed_at: String = "",
    val created_at: String = "",
)

@Serializable
data class Period(
    val id: String = "",
    val label: String = "",
    val start_date: String = "",
    val end_date: String = "",
    val status: String = "",
)

@Serializable
data class BankAccount(
    val id: String = "",
    val code: String = "",
    val name: String = "",
    val entity_code: String = "",
    val currency: String = "",
    val account_code: String = "",
    val opening_cents: Long = 0,
)

@Serializable
data class UnmatchedLine(
    val id: String = "",
    val reconciliation_id: String = "",
    val txn_date: String = "",
    val description: String = "",
    val amount_cents: Long = 0,
    val matched_rule_code: String = "",
    val suggested_account_code: String = "",
)

@Serializable
data class Document(
    val id: String = "",
    val employee_id: String = "",
    val doc_type: String = "",
    val title: String = "",
    val issuer: String = "",
    val issue_date: String = "",
    val expiry_date: String = "",
    val reference: String = "",
    val note: String = "",
    val days_to_expiry: Int = 0,
    val esign_status: String = "",
    val version: Int = 0,
)

@Serializable
data class OnboardStep(
    val id: String = "",
    val employee_id: String = "",
    val step_key: String = "",
    val label: String = "",
    val due_date: String = "",
    val status: String = "",
    val completed_at: String = "",
    val owner_role: String = "",
    val kind: String = "",
)

@Serializable
data class ApiKey(
    val id: String = "",
    val name: String = "",
    val scopes: List<String> = emptyList(),
    val created_at: String = "",
    val last_used_at: String = "",
    val revoked: Boolean = false,
)

@Serializable
data class Connector(
    val kind: String = "",
    val status: String = "",
    val name: String = "",
)

@Serializable
data class Expense(
    val id: String = "",
    val number: String = "",
    val claimant_name: String = "",
    val status: String = "",
    val claim_date: String = "",
    val net_cents: Long = 0,
    val tax_cents: Long = 0,
    val total_cents: Long = 0,
)

@Serializable
data class TaxProfile(
    val employee_id: String = "",
    val fed_exempt: Boolean = false,
    val fica_exempt: Boolean = false,
    val state_exempt: Boolean = false,
    val futa_exempt: Boolean = false,
    val filing_status: String = "single",
    val allowances: Int = 0,
    val extra_withholding_cents: Long = 0,
    val state_code: String = "",
    val guaranteed_net_cents: Long = 0,
    val tax_code: String = "",
    val student_loan_plan: String = "",
    val student_loan_threshold_cents: Long = 0,
    val tax_threshold_cents: Long = 0,
)

@Serializable
data class PayRun(
    val id: String = "",
    val label: String = "",
    val period_start: String = "",
    val period_end: String = "",
    val pay_date: String = "",
    val status: String = "",
    val run_type: String = "",
    val currency: String = "",
    val journal_id: String = "",
)

@Serializable
data class JournalLine(
    val account_code: String = "",
    val debit_cents: Long = 0,
    val credit_cents: Long = 0,
    val memo: String = "",
)

@Serializable
data class Journal(
    val id: String = "",
    val number: String = "",
    val date: String = "",
    val memo: String = "",
    val status: String = "",
    val total_debit_cents: Long = 0,
    val lines: List<JournalLine> = emptyList(),
)

@Serializable
data class PeriodCheck(
    val label: String = "",
    val ok: Boolean = false,
    val detail: String = "",
)

@Serializable
data class PeriodChecklistOut(
    val checks: List<PeriodCheck> = emptyList(),
)

@Serializable
data class AgingReport(
    val ar: Map<String, Long> = emptyMap(),
    val ap: Map<String, Long> = emptyMap(),
)

@Serializable
data class Invoice(
    val id: String = "",
    val number: String = "",
    val counterparty: String = "",
    val status: String = "",
    val issue_date: String = "",
    val due_date: String = "",
    val currency: String = "",
    val subtotal_cents: Long = 0,
    val tax_cents: Long = 0,
    val total_cents: Long = 0,
    val paid_cents: Long = 0,
    val credited_cents: Long = 0,
    val remaining_cents: Long = 0,
    val journal_id: String = "",
)

@Serializable
data class OpsAlert(
    val id: String = "",
    val kind: String = "",
    val message: String = "",
    val ref_id: String = "",
    val acknowledged: Boolean = false,
    val created_at: String = "",
)

@Serializable
data class AgentChat(
    val id: String = "",
    val title: String = "",
    val mode: String = "ask",
    val plan: Boolean = false,
    val model: String = "",
    val created_at: String = "",
    val updated_at: String = "",
)

@Serializable
data class AgentPending(
    val type: String = "",
    val tool_call_id: String = "",
    val name: String = "",
    val args: JsonObject? = null,
    val description: String = "",
)

@Serializable
data class AgentFile(
    val id: String = "",
    val name: String = "",
    val mime: String = "",
    val size: Long = 0,
    val created_at: String = "",
)

@Serializable
data class AgentMessage(
    val id: String = "",
    val role: String = "",
    val body: String = "",
    val created_at: String = "",
)

@Serializable
data class AgentChatDetail(
    val chat: AgentChat = AgentChat(),
    val messages: List<AgentMessage> = emptyList(),
    val pending: AgentPending? = null,
    val files: List<AgentFile> = emptyList(),
)

@Serializable
data class ChatsOut(val chats: List<AgentChat> = emptyList())

@Serializable
data class PendingOut(val pending: AgentPending? = null)

@Serializable
data class AgentConfig(
    val defaultModel: String = "",
    val anyReady: Boolean = false,
    val judgeReady: Boolean = false,
)

@Serializable
data class TeamMember(
    val id: String = "",
    val name: String = "",
    val job_title: String = "",
    val status: String = "",
)

@Serializable
data class BankChangeOut(val id: String = "")

@Serializable
data class EmployeeListOut(
    val items: List<Employee> = emptyList(),
    val total: Int = 0,
)

@Serializable
data class ErrorBody(
    val error: String? = null,
    val code: String = "",
    val message: String = "",
)

class ApiException(
    val status: Int,
    val code: String = "",
    override val message: String,
) : Exception(message) {
    val isAuth: Boolean get() = status == 401
    val isForbidden: Boolean get() = status == 403
    val isNotFound: Boolean get() = status == 404
    val isNetwork: Boolean get() = status == 0
}

@Serializable
data class RefCountry(
    val code: String = "",
    val name: String = "",
    val default_currency: String = "",
)

@Serializable
data class RefCurrency(
    val code: String = "",
    val name: String = "",
    val minor_units: Int = 2,
)

@Serializable
data class ReferenceData(
    val countries: List<RefCountry> = emptyList(),
    val currencies: List<RefCurrency> = emptyList(),
    val timezones: List<String> = emptyList(),
)

@Serializable
data class OrgView(
    val id: String = "",
    val name: String = "",
    val slug: String = "",
    val org_type: String = "",
    val country: String = "",
    val currency: String = "",
    val timezone: String = "",
    val location: String = "",
    val legal_name: String = "",
    val registration_number: String = "",
    val tax_id: String = "",
    val address: String = "",
    val created_at: String = "",
)

@Serializable
data class MemberView(
    val user_id: String = "",
    val email: String = "",
    val name: String = "",
    val role: String = "",
    val role_label: String = "",
    val status: String = "",
    val employee_id: String = "",
    val created_at: String = "",
)

@Serializable
data class InvitationView(
    val id: String = "",
    val email: String = "",
    val kind: String = "",
    val role_key: String = "",
    val role_label: String = "",
    val status: String = "",
    val max_uses: Int = 0,
    val uses: Int = 0,
    val expires_at: String = "",
    val created_at: String = "",
    val invited_by_name: String = "",
    val invite_url: String = "",
)
