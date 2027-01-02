package com.xeem.mobile.ui.main

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.xeem.mobile.data.AgentChat
import com.xeem.mobile.data.AgentPending
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.Bill
import com.xeem.mobile.data.LeaveBalance
import com.xeem.mobile.data.LeaveRequest
import com.xeem.mobile.data.LeaveType
import com.xeem.mobile.data.MeOut
import com.xeem.mobile.data.Punch
import com.xeem.mobile.data.QueueState
import com.xeem.mobile.data.SelfPayslip
import com.xeem.mobile.data.SelfView
import com.xeem.mobile.data.TeamMember
import com.xeem.mobile.data.Timesheet
import com.xeem.mobile.data.XeemJson
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.serialization.Serializable
import kotlinx.serialization.builtins.ListSerializer
import kotlinx.serialization.encodeToString
import java.time.DayOfWeek
import java.time.LocalDate
import java.time.temporal.TemporalAdjusters

@Serializable
enum class WaitingKind { LEAVE, BILL, BILL_POST, ALERT, AGENT_APPROVAL }

@Serializable
data class WaitingItem(
    val key: String,
    val kind: WaitingKind,
    val id: String,
    val title: String,
    val desc: String,
    val whenRaw: String = "",
    val bill: Bill? = null,
    val chatId: String = "",
    val pending: AgentPending? = null,
    val employeeName: String = "",
    val leave: LeaveRequest? = null,
)

data class MainUiState(
    val me: MeOut? = null,
    val self: SelfView? = null,
    val selfLoaded: Boolean = false,
    val punches: List<Punch> = emptyList(),
    val punchesLoaded: Boolean = false,
    val leaveRequests: List<LeaveRequest> = emptyList(),
    val leaveTypes: List<LeaveType> = emptyList(),
    val payslips: List<SelfPayslip> = emptyList(),
    val timesheets: List<Timesheet> = emptyList(),
    val waiting: List<WaitingItem> = emptyList(),
    val waitingLoaded: Boolean = false,
    val loading: Boolean = true,
    val refreshing: Boolean = false,
    val fromCache: Boolean = false,
    val error: String = "",
    val queue: QueueState = QueueState(),
    val clockBusy: Boolean = false,
    val lastUpdated: Long = 0L,
) {
    val employee get() = self?.employee
    val balances: List<LeaveBalance> get() = self?.leave_balances ?: emptyList()
    val isManager: Boolean get() = (me?.role_rank ?: 0) >= 3 || me?.role in setOf("owner", "admin", "manager")
    val isAdmin: Boolean get() = (me?.role_rank ?: 0) >= 4 || me?.role in setOf("owner", "admin")
    val currency: String get() = me?.organization?.currency.orEmpty()
    val orgName: String get() = me?.organization?.name.orEmpty()
}

class MainViewModel(private val container: AppContainer) : ViewModel() {
    private val repo = container.repository
    private val session = container.session
    private val json = XeemJson

    private val _state = MutableStateFlow(MainUiState())
    val state: StateFlow<MainUiState> = _state

    private val weekStart: LocalDate = LocalDate.now().with(TemporalAdjusters.previousOrSame(DayOfWeek.MONDAY))
    private val today: LocalDate = LocalDate.now()

    init {
        loadCache()
        viewModelScope.launch {
            container.queue.state.collect { q ->
                _state.update { it.copy(queue = q) }
            }
        }
        refresh(initial = true)
    }

    private fun loadCache() {
        val me = session.cachedMe()
        val self = repo.cachedSelf()
        val cachedPunches = repo.cachedPunches(self?.employee?.id.orEmpty(), weekStart.toString(), today.toString())
        val cachedPayslips = repo.cachedPayslips()
        val cachedWaiting: List<WaitingItem>? = session.cached("waiting")?.let {
            try { json.decodeFromString(ListSerializer(WaitingItem.serializer()), it) } catch (_: Exception) { null }
        }
        _state.update {
            it.copy(
                me = me,
                self = self,
                selfLoaded = self != null,
                punches = cachedPunches ?: it.punches,
                payslips = cachedPayslips ?: it.payslips,
                waiting = cachedWaiting ?: it.waiting,
                fromCache = me != null,
                lastUpdated = session.lastSync,
            )
        }
    }

    fun refresh(initial: Boolean = false) {
        viewModelScope.launch {
            _state.update { it.copy(refreshing = true, loading = initial && it.me == null, error = "") }
            var networkFailed = false
            var errorText = ""
            try {
                val me = repo.me()
                container.signedIn(me)
                _state.update { it.copy(me = me) }
            } catch (e: ApiException) {
                if (e.isNetwork) networkFailed = true else errorText = e.message
            }

            // Sync queued punches first so today's state is accurate.
            if (session.isSignedIn && !container.queue.state.value.isEmpty) {
                repo.syncPunches()
            }

            val self: SelfView? = try { repo.self() } catch (e: ApiException) {
                if (e.isNetwork) networkFailed = true
                repo.cachedSelf()
            }

            val empId = self?.employee?.id.orEmpty()
            val role = _state.value.me?.role.orEmpty()
            val roleRank = _state.value.me?.role_rank ?: 0

            coroutineScope {
                val punchesDef = async {
                    if (empId.isBlank()) emptyList() else try {
                        repo.punches(empId, weekStart.toString(), today.toString())
                    } catch (e: ApiException) {
                        if (e.isNetwork) networkFailed = true
                        repo.cachedPunches(empId, weekStart.toString(), today.toString()) ?: emptyList()
                    }
                }
                val leaveDef = async {
                    if (empId.isBlank()) emptyList() else try { repo.leaveRequests(empId) } catch (_: ApiException) { _state.value.leaveRequests }
                }
                val typesDef = async {
                    try { repo.leaveTypes() } catch (_: ApiException) { _state.value.leaveTypes }
                }
                val payslipsDef = async {
                    try { repo.payslips() } catch (e: ApiException) {
                        if (e.isNetwork) networkFailed = true
                        repo.cachedPayslips() ?: _state.value.payslips
                    }
                }
                val timesheetsDef = async {
                    if (empId.isBlank()) emptyList() else try { repo.timesheets(empId) } catch (_: ApiException) { _state.value.timesheets }
                }
                val waitingDef = async {
                    try { buildWaiting(role, roleRank) } catch (e: ApiException) {
                        if (e.isNetwork) networkFailed = true
                        _state.value.waiting
                    }
                }
                val punches = punchesDef.await()
                val leave = leaveDef.await()
                val types = typesDef.await()
                val payslips = payslipsDef.await()
                val timesheets = timesheetsDef.await()
                val waiting = waitingDef.await()

                // Refresh balances after self update where possible.
                val balances = self?.leave_balances ?: emptyList()
                val next = _state.value.copy(
                    self = self,
                    selfLoaded = true,
                    punches = punches,
                    punchesLoaded = true,
                    leaveRequests = leave,
                    leaveTypes = types,
                    payslips = payslips,
                    timesheets = timesheets,
                    waiting = waiting,
                    waitingLoaded = true,
                    loading = false,
                    refreshing = false,
                    fromCache = false,
                    error = if (networkFailed && _state.value.me != null) "Offline. Showing saved data from this phone." else errorText,
                    lastUpdated = System.currentTimeMillis(),
                )
                _state.value = next
                session.lastSync = System.currentTimeMillis()
                session.cache("waiting", json.encodeToString(ListSerializer(WaitingItem.serializer()), waiting))
                // keep employee balances fresh from self
                @Suppress("UNUSED_VARIABLE") val unused = balances
            }
        }
    }

    private suspend fun buildWaiting(role: String, roleRank: Int): List<WaitingItem> {
        val items = mutableListOf<WaitingItem>()
        var anyOk = false
        var lastError: ApiException? = null

        // Bills need approval or posting.
        try {
            val bills = repo.bills()
            anyOk = true
            bills.forEach { b ->
                if (b.status == "draft") {
                    items += WaitingItem(
                        key = "bill-${b.id}", kind = WaitingKind.BILL, id = b.id,
                        title = "Approve bill ${b.number.ifBlank { "" }}".trim(),
                        desc = "${b.counterparty.ifBlank { "Vendor" }} · ${com.xeem.mobile.ui.Formats.money(b.total_cents, b.currency)}" +
                            if (b.due_date.isNotBlank()) " · due ${com.xeem.mobile.ui.Formats.date(b.due_date)}" else "",
                        whenRaw = b.issue_date, bill = b,
                    )
                } else if (b.status == "approved" && b.journal_id.isBlank()) {
                    items += WaitingItem(
                        key = "billpost-${b.id}", kind = WaitingKind.BILL_POST, id = b.id,
                        title = "Post bill ${b.number.ifBlank { "" }}".trim(),
                        desc = "${b.counterparty.ifBlank { "Vendor" }} · ${com.xeem.mobile.ui.Formats.money(b.total_cents, b.currency)} · approved, ready for the ledger",
                        whenRaw = b.issue_date, bill = b,
                    )
                }
            }
        } catch (e: ApiException) { lastError = e }

        // Ops alerts are admin-only.
        if (roleRank >= 4 || role == "owner" || role == "admin") {
            try {
                val alerts = repo.alerts()
                anyOk = true
                alerts.filter { !it.acknowledged }.forEach { a ->
                    items += WaitingItem(
                        key = "alert-${a.id}", kind = WaitingKind.ALERT, id = a.id,
                        title = com.xeem.mobile.ui.Formats.titleCase(a.kind.ifBlank { "alert" }),
                        desc = a.message.ifBlank { "Xeem found something you should look at." },
                        whenRaw = a.created_at,
                    )
                }
            } catch (e: ApiException) { if (e.isNetwork) lastError = e }
        }

        // Team leave requests waiting for a manager.
        if (roleRank >= 3) {
            try {
                val pending = repo.api.get(
                    "/v1/leave-requests?status=pending",
                    ListSerializer(LeaveRequest.serializer()),
                )
                val team: List<TeamMember> = try { repo.team() } catch (_: ApiException) { emptyList() }
                val names = team.associate { it.id to it.name }
                val allowedIds = if (roleRank >= 4) null else team.map { it.id }.toSet()
                anyOk = true
                pending.filter { allowedIds == null || it.employee_id in allowedIds }.forEach { l ->
                    val who = names[l.employee_id] ?: "Team member"
                    items += WaitingItem(
                        key = "leave-${l.id}", kind = WaitingKind.LEAVE, id = l.id,
                        title = "${com.xeem.mobile.ui.Formats.titleCase(l.kind)} request",
                        desc = "$who · ${com.xeem.mobile.ui.Formats.dateRange(l.start_date, l.end_date)}",
                        whenRaw = l.start_date,
                        employeeName = who, leave = l,
                    )
                }
            } catch (e: ApiException) { if (e.isNetwork) lastError = e }
        }

        // Agent approvals across chats.
        try {
            val chats: List<AgentChat> = repo.chats()
            anyOk = true
            val withPending: List<Pair<AgentChat, AgentPending?>> = coroutineScope {
                chats.take(20).map { c ->
                    async {
                        val p = try { repo.pending(c.id) } catch (_: Exception) { null }
                        c to p
                    }
                }.awaitAll()
            }
            withPending.forEach { (c, p) ->
                if (p != null) {
                    items += WaitingItem(
                        key = "approval-${c.id}", kind = WaitingKind.AGENT_APPROVAL, id = c.id,
                        title = c.title.ifBlank { "Agent approval" },
                        desc = p.description.ifBlank { "Xeem wants to change something and needs your OK." },
                        whenRaw = c.updated_at.ifBlank { c.created_at },
                        chatId = c.id, pending = p,
                    )
                }
            }
        } catch (e: ApiException) {
            if (e.isNetwork) lastError = e
            // agent service may not be configured: that is not a hard error
        }

        if (!anyOk && lastError != null) throw lastError
        val order = mapOf(WaitingKind.AGENT_APPROVAL to 0, WaitingKind.LEAVE to 1, WaitingKind.BILL to 2, WaitingKind.BILL_POST to 3, WaitingKind.ALERT to 4)
        return items.sortedWith(compareBy({ order[it.kind] ?: 9 }, { -(com.xeem.mobile.ui.Formats.parseInstant(it.whenRaw)?.toEpochMilli() ?: 0L) }))
    }

    fun clockIn(note: String = "") {
        if (_state.value.clockBusy) return
        viewModelScope.launch {
            val empId = _state.value.employee?.id.orEmpty()
            if (empId.isBlank()) {
                _state.update { it.copy(error = "No employee record is linked to your login yet. Ask HR to link it.") }
                return@launch
            }
            _state.update { it.copy(clockBusy = true, error = "") }
            try {
                container.repository.clockInNow(empId, note)
            } finally {
                afterPunchChange()
            }
        }
    }

    fun clockOut() {
        if (_state.value.clockBusy) return
        viewModelScope.launch {
            val open = openPunchId()
            if (open == null) {
                _state.update { it.copy(error = "No open clock-in found. Refresh and try again.") }
                return@launch
            }
            _state.update { it.copy(clockBusy = true, error = "") }
            try {
                container.repository.clockOutNow(open)
            } finally {
                afterPunchChange()
            }
        }
    }

    private fun openPunchId(): String? {
        val st = _state.value
        val q = st.queue
        if (q.pendingIn != null) return container.queue.localPunchRef(q.pendingIn.clientRef)
        val todays = st.punches.filter { Formats_date(it.punch_in) == today.toString() }
        return todays.lastOrNull { it.punch_out.isBlank() }?.id
    }

    private suspend fun afterPunchChange() {
        val empId = _state.value.employee?.id.orEmpty()
        var freshError = ""
        if (empId.isNotBlank()) {
            try {
                val fresh = repo.punches(empId, weekStart.toString(), today.toString())
                _state.update { it.copy(punches = fresh, punchesLoaded = true) }
            } catch (_: Exception) { /* queued message stays below */ }
        }
        val err = container.queue.state.value.lastError
        if (err.isNotBlank()) freshError = err
        _state.update { it.copy(clockBusy = false, error = freshError) }
    }

    private fun Formats_date(raw: String): String {
        return com.xeem.mobile.ui.Formats.parseInstant(raw)
            ?.atZone(java.time.ZoneId.systemDefault())?.toLocalDate()?.toString() ?: raw.take(10)
    }

    fun clearMessage() {
        _state.update { it.copy(error = "") }
        container.queue.clearError()
    }

    fun decideAgentPending(chatId: String, approve: Boolean, onDone: (String?) -> Unit) {
        viewModelScope.launch {
            try {
                repo.resumeChat(
                    chatId = chatId,
                    decisionType = if (approve) "approve" else "reject",
                    message = if (approve) "" else "Not approved from the phone.",
                    onToken = {}, onPending = {}, onMessage = {}, onDone = {}, onError = { },
                )
                refresh()
                onDone(null)
            } catch (e: ApiException) {
                onDone(e.message)
            }
        }
    }

    fun switchOrg(tenantId: String, onDone: (String?) -> Unit) {
        viewModelScope.launch {
            try {
                repo.switchOrg(tenantId)
                val me = repo.me()
                container.signedIn(me)
                _state.update { it.copy(me = me, self = null, selfLoaded = false, leaveRequests = emptyList(), payslips = emptyList(), timesheets = emptyList(), waiting = emptyList()) }
                refresh()
                onDone(null)
            } catch (e: ApiException) {
                onDone(e.message)
            }
        }
    }

    // ---------- leave ----------

    fun submitLeave(kind: String, start: String, end: String, onDone: (String?) -> Unit) {
        viewModelScope.launch {
            val empId = _state.value.employee?.id.orEmpty()
            if (empId.isBlank()) { onDone("No employee record is linked to your login yet. Ask HR to link it."); return@launch }
            try {
                repo.createLeave(empId, kind, start, end)
                val leave = repo.leaveRequests(empId)
                val freshSelf = repo.self()
                _state.update { it.copy(leaveRequests = leave, self = freshSelf ?: it.self) }
                onDone(null)
            } catch (e: ApiException) {
                onDone(e.message)
            }
        }
    }

    fun decideLeave(id: String, approve: Boolean, onDone: (String?) -> Unit) {
        viewModelScope.launch {
            try {
                repo.decideLeave(id, approve)
                refresh()
                onDone(null)
            } catch (e: ApiException) {
                onDone(e.message)
            }
        }
    }

    // ---------- waiting ----------

    fun approveBill(id: String, onDone: (String?) -> Unit) {
        viewModelScope.launch {
            try { repo.approveBill(id); refresh(); onDone(null) } catch (e: ApiException) { onDone(e.message) }
        }
    }

    fun postBill(id: String, onDone: (String?) -> Unit) {
        viewModelScope.launch {
            try { repo.postBill(id); refresh(); onDone(null) } catch (e: ApiException) { onDone(e.message) }
        }
    }

    fun ackAlert(id: String, onDone: (String?) -> Unit) {
        viewModelScope.launch {
            try { repo.ackAlert(id); refresh(); onDone(null) } catch (e: ApiException) { onDone(e.message) }
        }
    }

    fun submitTimesheet(id: String, onDone: (String?) -> Unit) {
        viewModelScope.launch {
            try { repo.submitTimesheet(id); refresh(); onDone(null) } catch (e: ApiException) { onDone(e.message) }
        }
    }

    fun signOut() {
        repo.signOut()
        container.signedOut()
    }
}
