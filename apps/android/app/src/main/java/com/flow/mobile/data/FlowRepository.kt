package com.flow.mobile.data

import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.put
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId
import java.util.UUID

class FlowRepository(
    val api: ApiClient,
    val session: SessionStore,
    val queue: PunchQueue,
) {
    private val syncMutex = Mutex()
    private val json = FlowJson

    // ---------- auth ----------

    suspend fun login(email: String, password: String): AuthOut {
        val body = buildJsonObject {
            put("email", email.trim())
            put("password", password)
        }.toString()
        val out = api.post("/v1/auth/login", body, AuthOut.serializer(), authenticated = false)
        if (!out.mfa_required) onSignedIn(out)
        return out
    }

    suspend fun signup(name: String, email: String, password: String): AuthOut {
        val body = buildJsonObject {
            put("name", name.trim())
            put("email", email.trim())
            put("password", password)
        }.toString()
        val out = api.post("/v1/auth/signup", body, AuthOut.serializer(), authenticated = false)
        onSignedIn(out)
        return out
    }

    suspend fun verifyMfa(challenge: String, code: String): AuthOut {
        val body = buildJsonObject {
            put("challenge", challenge)
            put("code", code.trim())
        }.toString()
        val out = api.post("/v1/auth/mfa/verify", body, AuthOut.serializer(), authenticated = false)
        onSignedIn(out)
        return out
    }

    private suspend fun onSignedIn(out: AuthOut) {
        session.saveAuth(out)
        session.rememberServer(session.serverUrl)
        queue.clearAll()
        session.lastSync = 0L
        try { me() } catch (_: Exception) { /* profile loads later */ }
    }

    suspend fun forgotPassword(email: String) {
        api.postUnit("/v1/auth/forgot", buildJsonObject { put("email", email.trim()) }.toString(), authenticated = false)
    }

    suspend fun me(): MeOut {
        val me = api.get("/v1/me", MeOut.serializer())
        session.saveMe(me)
        return me
    }

    fun cachedMe(): MeOut? = session.cachedMe()

    suspend fun organizations(): List<OrgMembership> =
        api.get("/v1/organizations", ListSerializer(OrgMembership.serializer()))

    suspend fun switchOrg(tenantId: String) {
        api.postUnit("/v1/auth/switch-org", buildJsonObject { put("tenant_id", tenantId) }.toString())
        session.updateTenant(tenantId, "", "")
        session.clearCache()
        queue.clearAll()
        me()
    }

    fun signOut() {
        session.clearAuth()
        session.clearCache()
        session.lastSync = 0L
        queue.clearAll()
    }

    // ---------- self service ----------

    suspend fun self(): SelfView? {
        return try {
            val view = api.get("/v1/me/employee", SelfView.serializer())
            session.cache("self", json.encodeToString(SelfView.serializer(), view))
            view
        } catch (e: ApiException) {
            if (e.isNotFound) null else throw e
        }
    }

    fun cachedSelf(): SelfView? = session.cached("self")?.let {
        try { json.decodeFromString(SelfView.serializer(), it) } catch (_: Exception) { null }
    }

    suspend fun updateSelf(phone: String, emergencyContact: String) {
        val body = buildJsonObject {
            put("phone", phone.trim())
            put("emergency_contact", emergencyContact.trim())
        }.toString()
        api.request("PATCH", "/v1/me/employee", body)
        self()
    }

    suspend fun payslips(): List<SelfPayslip> {
        val list = api.get("/v1/me/payslips", ListSerializer(SelfPayslip.serializer()))
        session.cache("payslips", json.encodeToString(ListSerializer(SelfPayslip.serializer()), list))
        return list
    }

    fun cachedPayslips(): List<SelfPayslip>? = session.cached("payslips")?.let {
        try { json.decodeFromString(ListSerializer(SelfPayslip.serializer()), it) } catch (_: Exception) { null }
    }

    suspend fun payslipPdf(lineId: String): ByteArray = api.downloadPdf("/v1/me/payslip/$lineId/pdf")

    // ---------- time ----------

    suspend fun clockIn(employeeId: String, at: String, clientRef: String): Punch {
        val body = buildJsonObject {
            put("employee_id", employeeId)
            put("at", at)
            put("client_ref", clientRef)
            put("method", "mobile")
            put("place_name", "Mobile app")
        }.toString()
        return api.post("/v1/clock/in", body, Punch.serializer())
    }

    suspend fun clockOut(punchId: String, at: String): Punch {
        val body = buildJsonObject {
            put("punch_id", punchId)
            put("at", at)
            put("break_minutes", 0)
            put("method", "mobile")
            put("place_name", "Mobile app")
        }.toString()
        return api.post("/v1/clock/out", body, Punch.serializer())
    }

    suspend fun punches(employeeId: String, from: String, to: String): List<Punch> {
        val q = "employee_id=${enc(employeeId)}&from=${enc(from)}&to=${enc(to)}"
        val list = api.get("/v1/clock/punches?$q", ListSerializer(Punch.serializer()))
        session.cache("punches_${employeeId}_${from}_${to}", json.encodeToString(ListSerializer(Punch.serializer()), list))
        return list
    }

    fun cachedPunches(employeeId: String, from: String, to: String): List<Punch>? =
        session.cached("punches_${employeeId}_${from}_${to}")?.let {
            try { json.decodeFromString(ListSerializer(Punch.serializer()), it) } catch (_: Exception) { null }
        }

    suspend fun leaveTypes(): List<LeaveType> = api.get("/v1/leave-types", ListSerializer(LeaveType.serializer()))

    suspend fun leaveBalances(employeeId: String): List<LeaveBalance> =
        api.get("/v1/leave-balances?employee_id=${enc(employeeId)}", ListSerializer(LeaveBalance.serializer()))

    suspend fun leaveRequests(employeeId: String): List<LeaveRequest> =
        api.get("/v1/leave-requests?employee_id=${enc(employeeId)}", ListSerializer(LeaveRequest.serializer()))

    suspend fun createLeave(employeeId: String, kind: String, start: String, end: String): String {
        val body = buildJsonObject {
            put("employee_id", employeeId)
            put("kind", kind)
            put("start_date", start)
            put("end_date", end)
        }.toString()
        return api.post("/v1/leave-requests", body, IdOut.serializer()).id
    }

    suspend fun decideLeave(id: String, approve: Boolean) {
        api.postUnit("/v1/leave-requests/${enc(id)}/decide", buildJsonObject { put("approve", approve) }.toString())
    }

    suspend fun team(): List<TeamMember> = api.get("/v1/me/team", ListSerializer(TeamMember.serializer()))

    suspend fun timesheets(employeeId: String): List<Timesheet> =
        api.get("/v1/timesheets?employee_id=${enc(employeeId)}", ListSerializer(Timesheet.serializer()))

    suspend fun timesheet(id: String): Timesheet = api.get("/v1/timesheets/${enc(id)}", Timesheet.serializer())

    suspend fun submitTimesheet(id: String) {
        api.postUnit("/v1/timesheets/${enc(id)}/submit")
    }

    // ---------- waiting / approvals ----------

    suspend fun bills(): List<Bill> = api.get("/v1/bills", ListSerializer(Bill.serializer()))

    suspend fun alerts(): List<OpsAlert> = api.get("/v1/ops/alerts", ListSerializer(OpsAlert.serializer()))

    suspend fun ackAlert(id: String) {
        api.postUnit("/v1/ops/alerts/${enc(id)}/ack")
    }

    suspend fun approveBill(id: String) {
        api.postUnit("/v1/bills/${enc(id)}/approve")
    }

    suspend fun postBill(id: String) {
        api.postUnit("/v1/bills/${enc(id)}/post")
    }

    suspend fun bankChange(employeeId: String, holder: String, routingLast4: String, accountLast4: String): String {
        val body = buildJsonObject {
            put("employee_id", employeeId)
            put("holder", holder.trim())
            put("routing_last4", routingLast4)
            put("account_last4", accountLast4)
        }.toString()
        return api.post("/v1/bank-change-requests", body, BankChangeOut.serializer()).id
    }

    // ---------- agent chat ----------

    suspend fun agentConfig(): AgentConfig = api.get("/v1/agent/config", AgentConfig.serializer(), base = api.agentBase)

    suspend fun chats(): List<AgentChat> = api.get("/v1/agent/chats", ChatsOut.serializer(), base = api.agentBase).chats

    suspend fun createChat(title: String = "New conversation", mode: String = "ask"): AgentChat {
        val body = buildJsonObject { put("title", title); put("mode", mode) }.toString()
        return api.post("/v1/agent/chats", body, ChatOut.serializer(), base = api.agentBase).chat
    }

    suspend fun renameChat(id: String, title: String): AgentChat {
        val body = buildJsonObject { put("title", title) }.toString()
        return api.patch("/v1/agent/chats/${enc(id)}", body, ChatOut.serializer(), base = api.agentBase).chat
    }

    suspend fun setChatMode(id: String, mode: String): AgentChat {
        val body = buildJsonObject { put("mode", mode) }.toString()
        return api.patch("/v1/agent/chats/${enc(id)}", body, ChatOut.serializer(), base = api.agentBase).chat
    }

    suspend fun deleteChat(id: String) {
        api.deleteUnit("/v1/agent/chats/${enc(id)}", base = api.agentBase)
    }

    suspend fun chat(id: String): AgentChatDetail = api.get("/v1/agent/chats/${enc(id)}", AgentChatDetail.serializer(), base = api.agentBase)

    suspend fun pending(chatId: String): AgentPending? =
        api.get("/v1/agent/chats/${enc(chatId)}/pending", PendingOut.serializer(), base = api.agentBase).pending

    suspend fun uploadChatFile(chatId: String, name: String, mime: String, bytes: ByteArray): AgentFile {
        val raw = api.uploadFile("/v1/agent/chats/${enc(chatId)}/files", name, mime, bytes, base = api.agentBase)
        return FlowJson.decodeFromString(UploadOut.serializer(), raw).file
    }

    suspend fun sendChatMessage(
        chatId: String,
        text: String,
        fileIds: List<String> = emptyList(),
        onToken: (String) -> Unit,
        onPending: (AgentPending) -> Unit,
        onMessage: (AgentMessage) -> Unit,
        onDone: (AgentPending?) -> Unit,
        onError: (String) -> Unit,
    ) {
        val body = buildJsonObject {
            put("text", text)
            if (fileIds.isNotEmpty()) put("fileIds", kotlinx.serialization.json.JsonArray(fileIds.map { JsonPrimitive(it) }))
        }.toString()
        api.stream("/v1/agent/chats/${enc(chatId)}/messages", body) { event, data ->
            handleAgentEvent(event, data, onToken, onPending, onMessage, onDone, onError)
        }
    }

    suspend fun resumeChat(
        chatId: String,
        decisionType: String,
        message: String,
        onToken: (String) -> Unit,
        onPending: (AgentPending) -> Unit,
        onMessage: (AgentMessage) -> Unit,
        onDone: (AgentPending?) -> Unit,
        onError: (String) -> Unit,
    ) {
        val body = buildJsonObject {
            put("decision", buildJsonObject {
                put("type", decisionType)
                if (message.isNotBlank()) put("message", message)
            })
        }.toString()
        api.stream("/v1/agent/chats/${enc(chatId)}/resume", body) { event, data ->
            handleAgentEvent(event, data, onToken, onPending, onMessage, onDone, onError)
        }
    }

    private fun handleAgentEvent(
        event: String,
        data: String,
        onToken: (String) -> Unit,
        onPending: (AgentPending) -> Unit,
        onMessage: (AgentMessage) -> Unit,
        onDone: (AgentPending?) -> Unit,
        onError: (String) -> Unit,
    ) {
        try {
            when (event) {
                "token" -> {
                    val obj = FlowJson.parseToJsonElement(data) as? kotlinx.serialization.json.JsonObject ?: return
                    val text = obj["text"]?.let { (it as? JsonPrimitive)?.content } ?: ""
                    if (text.isNotEmpty()) onToken(text)
                }
                "pending" -> {
                    val obj = FlowJson.parseToJsonElement(data) as? kotlinx.serialization.json.JsonObject ?: return
                    obj["pending"]?.let {
                        val p = FlowJson.decodeFromJsonElement(AgentPending.serializer(), it)
                        onPending(p)
                    }
                }
                "message" -> {
                    val m = FlowJson.decodeFromString(AgentMessage.serializer(), data)
                    onMessage(m)
                }
                "error" -> {
                    val obj = FlowJson.parseToJsonElement(data) as? kotlinx.serialization.json.JsonObject
                    val msg = obj?.get("message")?.let { (it as? JsonPrimitive)?.content } ?: "Something went wrong. Try again."
                    onError(msg)
                }
                "done" -> {
                    val obj = FlowJson.parseToJsonElement(data) as? kotlinx.serialization.json.JsonObject
                    val pendingEl = obj?.get("pending")
                    val p = if (pendingEl != null && pendingEl !is kotlinx.serialization.json.JsonNull) {
                        try { FlowJson.decodeFromJsonElement(AgentPending.serializer(), pendingEl) } catch (_: Exception) { null }
                    } else null
                    onDone(p)
                }
            }
        } catch (_: Exception) { /* ignore malformed event */ }
    }

    // ---------- employees ----------

    suspend fun employees(): List<Employee> =
        api.get("/v1/employees", EmployeeListOut.serializer()).items

    suspend fun employee(id: String): Employee = api.get("/v1/employees/${enc(id)}", Employee.serializer())

    suspend fun createEmployee(
        firstName: String,
        lastName: String,
        email: String,
        jobTitle: String,
        startDate: String,
        workerType: String = "employee",
        nationality: String = "",
        dateOfBirth: String = "",
    ): Employee {
        val body = buildJsonObject {
            put("first_name", firstName.trim())
            put("last_name", lastName.trim())
            if (email.isNotBlank()) put("email", email.trim())
            if (jobTitle.isNotBlank()) put("job_title", jobTitle.trim())
            put("start_date", startDate.trim())
            if (workerType.isNotBlank()) put("worker_type", workerType.trim())
            if (nationality.isNotBlank()) put("nationality", nationality.trim())
            if (dateOfBirth.isNotBlank()) put("date_of_birth", dateOfBirth.trim())
        }.toString()
        return api.post("/v1/employees", body, Employee.serializer())
    }

    suspend fun updateEmployee(id: String, fields: Map<String, String>): Employee {
        val body = buildJsonObject { fields.forEach { (k, v) -> put(k, v) } }.toString()
        api.request("PATCH", "/v1/employees/${enc(id)}/record", body)
        return employee(id)
    }

    suspend fun workerTypes(): List<WorkerType> =
        api.get("/v1/worker-types", ListSerializer(WorkerType.serializer()))

    suspend fun createWorkerType(name: String): WorkerType {
        val body = buildJsonObject {
            put("name", name.trim())
        }.toString()
        return api.post("/v1/worker-types", body, WorkerType.serializer())
    }

    suspend fun taxProfile(id: String): TaxProfile =
        try { api.get("/v1/employees/${enc(id)}/tax-profile", TaxProfile.serializer()) } catch (_: Exception) { TaxProfile(employee_id = id) }

    suspend fun saveTaxProfile(id: String, tp: TaxProfile) {
        val body = buildJsonObject {
            put("fed_exempt", tp.fed_exempt)
            put("fica_exempt", tp.fica_exempt)
            put("state_exempt", tp.state_exempt)
            put("futa_exempt", tp.futa_exempt)
            put("filing_status", tp.filing_status)
            put("allowances", tp.allowances)
            put("extra_withholding_cents", tp.extra_withholding_cents)
            put("state_code", tp.state_code)
            put("guaranteed_net_cents", tp.guaranteed_net_cents)
            put("tax_code", tp.tax_code)
            put("student_loan_plan", tp.student_loan_plan)
            put("student_loan_threshold_cents", tp.student_loan_threshold_cents)
            put("tax_threshold_cents", tp.tax_threshold_cents)
        }.toString()
        api.postUnit("/v1/employees/${enc(id)}/tax-profile", body)
    }

    suspend fun changeEmployeeStatus(id: String, status: String, reason: String = "") {
        api.postUnit("/v1/employees/${enc(id)}/status", buildJsonObject { put("status", status); put("reason", reason) }.toString())
    }

    suspend fun terminateEmployee(id: String, endDate: String, reason: String = "") {
        val body = buildJsonObject {
            put("end_date", endDate.trim())
            if (reason.isNotBlank()) put("reason", reason.trim())
        }.toString()
        api.postUnit("/v1/employees/${enc(id)}/terminate", body)
    }

    suspend fun addTerm(
        employeeId: String,
        kind: String,
        amountCents: Long,
        payFrequency: String,
        effectiveFrom: String,
        hoursPerPeriod: String = "",
        fte: String = "",
    ) {
        val body = buildJsonObject {
            put("employee_id", employeeId)
            put("kind", kind.trim())
            put("amount_cents", amountCents)
            put("pay_frequency", payFrequency.trim())
            put("effective_from", effectiveFrom.trim())
            if (hoursPerPeriod.isNotBlank()) put("hours_per_period", hoursPerPeriod.trim())
            if (fte.isNotBlank()) put("fte", fte.trim())
        }.toString()
        api.postUnit("/v1/employees/terms", body)
    }

    suspend fun saveTaxProfile(id: String, fields: Map<String, String>) {
        val body = buildJsonObject { fields.forEach { (k, v) -> put(k, v) } }.toString()
        api.postUnit("/v1/employees/${enc(id)}/tax-profile", body)
    }

    suspend fun departments(): List<JsonObject> =
        try { json.decodeFromString(ListSerializer(JsonObject.serializer()), api.request("GET", "/v1/departments")) } catch (_: Exception) { emptyList() }

    suspend fun createDepartment(name: String) {
        val body = buildJsonObject { put("name", name.trim()) }.toString()
        api.postUnit("/v1/departments", body)
    }

    suspend fun teams(): List<JsonObject> =
        try { json.decodeFromString(ListSerializer(JsonObject.serializer()), api.request("GET", "/v1/teams")) } catch (_: Exception) { emptyList() }

    suspend fun locations(): List<JsonObject> =
        try { json.decodeFromString(ListSerializer(JsonObject.serializer()), api.request("GET", "/v1/locations")) } catch (_: Exception) { emptyList() }

    suspend fun createLocation(name: String) {
        val body = buildJsonObject { put("name", name.trim()) }.toString()
        api.postUnit("/v1/locations", body)
    }

    // ---------- accounting: invoices and bills ----------

    suspend fun invoices(status: String = ""): List<Invoice> {
        val q = if (status.isBlank()) "" else "?status=${enc(status)}"
        return try { json.decodeFromString(ListSerializer(Invoice.serializer()), api.request("GET", "/v1/invoices$q")) } catch (_: Exception) { emptyList() }
    }

    suspend fun invoice(id: String): Invoice? =
        try { json.decodeFromString(Invoice.serializer(), api.request("GET", "/v1/invoices/${enc(id)}")) } catch (_: Exception) { null }

    suspend fun voidInvoice(id: String) { api.postUnit("/v1/invoices/${enc(id)}/void") }
    suspend fun holdInvoice(id: String) { api.postUnit("/v1/invoices/${enc(id)}/hold") }
    suspend fun releaseInvoice(id: String) { api.postUnit("/v1/invoices/${enc(id)}/release") }
    suspend fun writeOffInvoice(id: String) { api.postUnit("/v1/invoices/${enc(id)}/write-off") }

    suspend fun bills(status: String = ""): List<Bill> {
        val q = if (status.isBlank()) "" else "?status=${enc(status)}"
        return try { json.decodeFromString(ListSerializer(Bill.serializer()), api.request("GET", "/v1/bills$q")) } catch (_: Exception) { emptyList() }
    }

    suspend fun bill(id: String): Bill? =
        try { json.decodeFromString(Bill.serializer(), api.request("GET", "/v1/bills/${enc(id)}")) } catch (_: Exception) { null }

    suspend fun holdBill(id: String) { api.postUnit("/v1/bills/${enc(id)}/hold") }
    suspend fun releaseBill(id: String) { api.postUnit("/v1/bills/${enc(id)}/release") }

    suspend fun recordPayment(invoiceId: String? = null, billId: String? = null, amountCents: Long, date: String, method: String = "bank") {
        val body = buildJsonObject {
            if (!invoiceId.isNullOrBlank()) put("invoice_id", invoiceId)
            if (!billId.isNullOrBlank()) put("bill_id", billId)
            put("amount_cents", amountCents)
            put("date", date)
            put("method", method)
        }.toString()
        api.postUnit("/v1/payments", body)
    }

    // ---------- journals ----------
    suspend fun journals(): List<Journal> =
        try { json.decodeFromString(ListSerializer(Journal.serializer()), api.request("GET", "/v1/journals")) } catch (_: Exception) { emptyList() }

    suspend fun postJournal(id: String) { api.postUnit("/v1/journals/${enc(id)}/post") }
    suspend fun reverseJournal(id: String) { api.postUnit("/v1/journals/${enc(id)}/reverse") }

    // ---------- reports ----------
    suspend fun trialBalance(asOf: String = ""): TrialBalance =
        try { json.decodeFromString(TrialBalance.serializer(), api.request("GET", "/v1/reports/trial-balance?as_of=${enc(asOf.ifBlank { java.time.LocalDate.now().toString() })}")) } catch (_: Exception) { TrialBalance() }

    suspend fun plRange(from: String, to: String): String =
        try { api.request("GET", "/v1/reports/pl?from=${enc(from)}&to=${enc(to)}") } catch (_: Exception) { "" }

    suspend fun balanceSheet(asOf: String = ""): String =
        try { api.request("GET", "/v1/reports/balance-sheet?as_of=${enc(asOf.ifBlank { java.time.LocalDate.now().toString() })}") } catch (_: Exception) { "" }

    suspend fun aging(): String =
        try { api.request("GET", "/v1/reports/aging") } catch (_: Exception) { "" }

    suspend fun agingReport(): AgingReport =
        api.get("/v1/reports/aging", AgingReport.serializer())

    // ---------- payroll: pay runs ----------
    suspend fun payRuns(): List<PayRun> =
        try { json.decodeFromString(ListSerializer(PayRun.serializer()), api.request("GET", "/v1/pay-runs")) } catch (_: Exception) { emptyList() }

    suspend fun calculatePayRun(id: String) { api.postUnit("/v1/pay-runs/${enc(id)}/calculate") }
    suspend fun approvePayRun(id: String) { api.postUnit("/v1/pay-runs/${enc(id)}/approve") }
    suspend fun postPayRun(id: String) { api.postUnit("/v1/pay-runs/${enc(id)}/post") }
    suspend fun voidPayRun(id: String) { api.postUnit("/v1/pay-runs/${enc(id)}/void") }

    // ---------- expenses ----------
    suspend fun expenses(): List<Expense> =
        try { json.decodeFromString(ListSerializer(Expense.serializer()), api.request("GET", "/v1/expenses")) } catch (_: Exception) { emptyList() }

    suspend fun approveExpense(id: String) { api.postUnit("/v1/expenses/${enc(id)}/approve") }
    suspend fun payExpense(id: String, date: String, method: String = "bank", bankCode: String = "") {
        val body = buildJsonObject {
            put("date", date); put("method", method); if (bankCode.isNotBlank()) put("bank_account_code", bankCode)
        }.toString()
        api.postUnit("/v1/expenses/${enc(id)}/pay", body)
    }

    // ---------- leave (team) ----------
    suspend fun leaveRequestsByStatus(status: String = ""): List<LeaveRequest> =
        try { json.decodeFromString(ListSerializer(LeaveRequest.serializer()), api.request("GET", "/v1/leave-requests?status=${enc(status)}")) } catch (_: Exception) { emptyList() }


    // ---------- timesheets ----------
    suspend fun timesheetsByStatus(status: String = ""): List<Timesheet> =
        try { json.decodeFromString(ListSerializer(Timesheet.serializer()), api.request("GET", "/v1/timesheets?status=${enc(status)}")) } catch (_: Exception) { emptyList() }

    suspend fun approveTimesheet(id: String) { api.postUnit("/v1/timesheets/${enc(id)}/approve") }
    suspend fun rejectTimesheet(id: String, reason: String) { api.postUnit("/v1/timesheets/${enc(id)}/reject", buildJsonObject { put("reason", reason) }.toString()) }

    // ---------- VAT filings ----------
    suspend fun vatFilings(): List<VATFiling> =
        try { json.decodeFromString(ListSerializer(VATFiling.serializer()), api.request("GET", "/v1/vat-filings")) } catch (_: Exception) { emptyList() }

    suspend fun createVATFiling(from: String, to: String, note: String = ""): VATFiling =
        json.decodeFromString(VATFiling.serializer(), api.request("POST", "/v1/vat-filings", buildJsonObject { put("from", from); put("to", to); if (note.isNotBlank()) put("note", note) }.toString()))

    suspend fun fileVATFiling(id: String, reference: String = "") {
        api.postUnit("/v1/vat-filings/${enc(id)}/file", buildJsonObject { if (reference.isNotBlank()) put("reference", reference) }.toString())
    }

    // ---------- periods / month close ----------
    suspend fun periods(): List<Period> =
        try { json.decodeFromString(ListSerializer(Period.serializer()), api.request("GET", "/v1/periods")) } catch (_: Exception) { emptyList() }

    suspend fun lockPeriod(id: String) { api.postUnit("/v1/periods/${enc(id)}/lock") }
    suspend fun reopenPeriod(id: String, reason: String) { api.postUnit("/v1/periods/${enc(id)}/reopen", buildJsonObject { put("reason", reason) }.toString()) }
    suspend fun periodChecklist(id: String, lock: Boolean = false, force: Boolean = false): List<PeriodCheck> {
        val body = buildJsonObject { put("lock", lock); put("force", force) }.toString()
        val raw = api.request("POST", "/v1/periods/${enc(id)}/checklist", body)
        return json.decodeFromString(PeriodChecklistOut.serializer(), raw).checks
    }
    suspend fun createPeriod(label: String, start: String, end: String) {
        val body = buildJsonObject { put("label", label.trim()); put("start_date", start); put("end_date", end) }.toString()
        api.postUnit("/v1/periods", body)
    }

    // ---------- bank accounts ----------
    suspend fun bankAccounts(): List<BankAccount> =
        try { json.decodeFromString(ListSerializer(BankAccount.serializer()), api.request("GET", "/v1/bank-accounts")) } catch (_: Exception) { emptyList() }

    suspend fun createBankAccount(code: String, name: String, currency: String, accountCode: String, openingCents: Long) {
        val body = buildJsonObject {
            put("code", code.trim()); put("name", name.trim()); put("currency", currency.trim().uppercase())
            put("account_code", accountCode.trim()); put("opening_cents", openingCents)
        }.toString()
        api.postUnit("/v1/bank-accounts", body)
    }

    // ---------- bank reconciliation ----------
    suspend fun unmatchedLines(): List<UnmatchedLine> =
        try { json.decodeFromString(ListSerializer(UnmatchedLine.serializer()), api.request("GET", "/v1/bank-imports/unmatched")) } catch (_: Exception) { emptyList() }

    // ---------- records: documents ----------
    suspend fun documents(employeeId: String = "", expiringWithinDays: Int = 0): List<Document> =
        try { json.decodeFromString(ListSerializer(Document.serializer()), api.request("GET", "/v1/documents?employee_id=${enc(employeeId)}&expiring_within_days=$expiringWithinDays")) } catch (_: Exception) { emptyList() }

    // ---------- onboarding ----------
    suspend fun onboardingSteps(employeeId: String = ""): List<OnboardStep> =
        try { json.decodeFromString(ListSerializer(OnboardStep.serializer()), api.request("GET", "/v1/onboarding-steps?employee_id=${enc(employeeId)}")) } catch (_: Exception) { emptyList() }

    suspend fun setOnboardingStep(employeeId: String, stepKey: String, label: String = "", dueDate: String = "", status: String = "done", note: String = "") {
        api.postUnit("/v1/onboarding-steps", buildJsonObject {
            put("employee_id", employeeId); put("step_key", stepKey); put("label", label); put("due_date", dueDate); put("status", status); put("note", note)
        }.toString())
    }

    // ---------- settings ----------
    suspend fun apiKeys(): List<ApiKey> =
        try { json.decodeFromString(ListSerializer(ApiKey.serializer()), api.request("GET", "/v1/api-keys")) } catch (_: Exception) { emptyList() }

    suspend fun revokeApiKey(id: String) { api.postUnit("/v1/api-keys/${enc(id)}/revoke") }

    suspend fun connectors(): List<Connector> =
        try { json.decodeFromString(ListSerializer(Connector.serializer()), api.request("GET", "/v1/connectors")) } catch (_: Exception) { emptyList() }

    // ---------- invoices create ----------
    suspend fun createInvoiceRaw(body: String): String = api.request("POST", "/v1/invoices", body)

    // ---------- bills create ----------
    suspend fun createBillRaw(body: String): String = api.request("POST", "/v1/bills", body)

    // ---------- organizations, members, invitations ----------

    suspend fun organization(): OrgView = api.get("/v1/organization", OrgView.serializer())

    suspend fun reference(): ReferenceData = api.get("/v1/reference", ReferenceData.serializer())

    suspend fun createOrganization(
        name: String,
        orgType: String,
        country: String,
        currency: String,
        timezone: String,
        location: String = "",
    ): OrgView {
        val body = buildJsonObject {
            put("name", name.trim())
            put("org_type", orgType.trim())
            put("country", country.trim().uppercase())
            put("currency", currency.trim().uppercase())
            put("timezone", timezone.trim())
            put("location", location.trim())
        }.toString()
        val org = api.post("/v1/organizations", body, OrgView.serializer())
        switchOrg(org.id)
        return org
    }

    suspend fun updateOrganization(fields: Map<String, String>): OrgView {
        val body = buildJsonObject { fields.forEach { (k, v) -> put(k, v) } }.toString()
        val raw = api.request("PATCH", "/v1/organization", body)
        return json.decodeFromString(OrgView.serializer(), raw)
    }

    suspend fun members(): List<MemberView> =
        api.get("/v1/members", ListSerializer(MemberView.serializer()))

    suspend fun invitations(): List<InvitationView> =
        api.get("/v1/invitations", ListSerializer(InvitationView.serializer()))

    suspend fun invite(email: String, role: String): InvitationView {
        val body = buildJsonObject {
            put("email", email.trim())
            put("role", role)
        }.toString()
        return api.post("/v1/invitations", body, InvitationView.serializer())
    }

    suspend fun resendInvitation(id: String) {
        api.postUnit("/v1/invitations/${enc(id)}/resend")
    }

    suspend fun revokeInvitation(id: String) {
        api.postUnit("/v1/invitations/${enc(id)}/revoke")
    }

    suspend fun updateMemberRole(userId: String, role: String) {
        val body = buildJsonObject { put("role", role) }.toString()
        api.request("PATCH", "/v1/members/${enc(userId)}", body)
    }

    suspend fun suspendMember(userId: String) {
        api.postUnit("/v1/members/${enc(userId)}/suspend")
    }

    suspend fun restoreMember(userId: String) {
        api.postUnit("/v1/members/${enc(userId)}/restore")
    }

    suspend fun removeMember(userId: String) {
        api.request("DELETE", "/v1/members/${enc(userId)}")
    }

    // ---------- push notifications ----------

    suspend fun registerDeviceToken(token: String) {
        val body = buildJsonObject {
            put("token", token.trim())
            put("platform", "android")
        }.toString()
        api.postUnit("/v1/me/device-tokens", body)
    }

    // ---------- clock with offline queue ----------

    suspend fun clockInNow(employeeId: String, note: String = ""): String {
        val now = Instant.now().toString()
        val clientRef = UUID.randomUUID().toString()
        queue.enqueueIn(clientRef, now, note)
        syncPunches()
        return queue.state.value.lastError
    }

    suspend fun clockOutNow(punchId: String) {
        queue.enqueueOut(punchId, Instant.now().toString())
        syncPunches()
    }

    /**
     * Push queued punches to the server. Network failures keep the queue and
     * surface a message. Server rejections drop the rejected item and show
     * the server's reason so nothing is silently lost.
     */
    suspend fun syncPunches(): QueueState = syncMutex.withLock {
        var state = queue.state.value
        if (state.isEmpty) return state
        val employeeId = try {
            self()?.employee?.id
        } catch (e: ApiException) {
            if (e.isNetwork) {
                queue.setError("Offline. Your punch is saved on this phone and will sync when you have a connection.")
                return queue.state.value
            }
            ""
        } ?: ""
        if (employeeId.isBlank()) {
            queue.setError("No employee record is linked to your login yet. Ask HR to link it.")
            return queue.state.value
        }

        var pendingIn = state.pendingIn
        var pendingOuts = state.pendingOuts

        if (pendingIn != null) {
            try {
                val punch = clockIn(employeeId, pendingIn.at, pendingIn.clientRef)
                val localRef = queue.localPunchRef(pendingIn.clientRef)
                pendingOuts = pendingOuts.map { if (it.targetRef == localRef) it.copy(targetRef = punch.id) else it }
                pendingIn = null
                queue.setPendingIn(null)
                queue.setPendingOuts(pendingOuts)
                queue.clearError()
            } catch (e: ApiException) {
                if (e.isNetwork) {
                    queue.setError("Offline. Your punch is saved on this phone and will sync when you have a connection.")
                    return queue.state.value
                }
                pendingIn = null
                queue.setPendingIn(null)
                queue.setError(e.message)
            }
        }

        val remaining = pendingOuts.toMutableList()
        while (remaining.isNotEmpty()) {
            val out = remaining.first()
            try {
                clockOut(out.targetRef, out.at)
                remaining.removeAt(0)
                queue.setPendingOuts(remaining.toList())
                queue.clearError()
            } catch (e: ApiException) {
                if (e.isNetwork) {
                    queue.setError("Offline. Your punch-out is saved on this phone and will sync when you have a connection.")
                    return queue.state.value
                }
                remaining.removeAt(0)
                queue.setPendingOuts(remaining.toList())
                queue.setError(e.message)
            }
        }
        state = queue.state.value
        session.lastSync = System.currentTimeMillis()
        state
    }

    companion object {
        fun enc(s: String): String = java.net.URLEncoder.encode(s, "UTF-8")
    }
}

@kotlinx.serialization.Serializable
data class ChatOut(val chat: AgentChat = AgentChat())

@kotlinx.serialization.Serializable
data class UploadOut(val file: AgentFile = AgentFile())
