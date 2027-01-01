package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.Employee
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.FlowTextField
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.SectionHeader
import com.flow.mobile.ui.StatusPill
import kotlinx.coroutines.launch

private val employeeStatuses = listOf("" to "All", "active" to "Active", "probation" to "Probation", "suspended" to "Suspended", "exited" to "Exited")

@Composable
private fun EmpScreenTop(
    title: String,
    subtitle: String,
    onBack: (() -> Unit)?,
    onRefresh: (() -> Unit)? = null,
    refreshing: Boolean = false,
) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (onBack != null) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
        } else {
            Spacer(Modifier.width(8.dp))
        }
        Column(modifier = Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.headlineLarge)
            if (subtitle.isNotBlank()) {
                Text(subtitle, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        if (onRefresh != null) {
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = onRefresh, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun EmployeesScreen(
    app: AppContainer,
    onBack: () -> Unit,
    onOpenEmployee: (String) -> Unit = {},
    onCreate: () -> Unit = {},
    onOpenMembers: () -> Unit = {},
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var employees by remember { mutableStateOf<List<Employee>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var query by rememberSaveable { mutableStateOf("") }
    var statusFilter by rememberSaveable { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                employees = repo.employees()
            } catch (e: ApiException) {
                error = e.message
            } finally {
                loading = false
                refreshing = false
            }
        }
    }

    LaunchedEffect(Unit) { load() }

    val filtered = employees.filter { e ->
        val q = query.trim().lowercase()
        val matchesQuery = q.isBlank() ||
            e.fullName.lowercase().contains(q) ||
            e.email.lowercase().contains(q) ||
            e.job_title.lowercase().contains(q) ||
            e.employee_number.lowercase().contains(q)
        val matchesStatus = statusFilter.isBlank() || e.status.equals(statusFilter, ignoreCase = true)
        matchesQuery && matchesStatus
    }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        EmpScreenTop(title = "People", subtitle = "Employees in this organization", onBack = onBack, onRefresh = { load() }, refreshing = refreshing)

        Column(modifier = Modifier.padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            if (error.isNotBlank()) ErrorBanner(error, onRetry = { load() })

            FlowTextField(
                value = query,
                onValueChange = { query = it },
                label = "Search",
                placeholder = "Name, email, title, number",
            )

            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                employeeStatuses.forEach { (key, label) ->
                    FilterChip(
                        selected = statusFilter == key,
                        onClick = { statusFilter = key },
                        label = { Text(label) },
                        shape = RoundedCornerShape(999.dp),
                        colors = FilterChipDefaults.filterChipColors(
                            selectedContainerColor = MaterialTheme.colorScheme.primary,
                            selectedLabelColor = MaterialTheme.colorScheme.onPrimary,
                        ),
                    )
                }
            }

            FlowButton(text = "Add employee", icon = Icons.Rounded.Add, onClick = onCreate)
            FlowSecondaryButton(text = "Members & invitations", onClick = onOpenMembers, modifier = Modifier.fillMaxWidth())
        }

        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (loading) {
                item { FlowCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading people…", style = MaterialTheme.typography.bodyMedium) } } }
            } else if (filtered.isEmpty()) {
                item { EmptyState(icon = Icons.Rounded.Person, title = "No employees", body = "Add your first employee to get started.") }
            } else {
                items(filtered, key = { it.id }) { e ->
                    EmployeeRow(e) { onOpenEmployee(e.id) }
                }
            }
        }
    }
}

@Composable
private fun EmployeeRow(e: Employee, onClick: () -> Unit) {
    FlowCard(onClick = onClick) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(modifier = Modifier.weight(1f)) {
                Text(e.fullName.ifBlank { e.email.ifBlank { "Unnamed" } }, style = MaterialTheme.typography.titleSmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(
                    listOf(e.job_title, e.employee_number, e.email).filter { it.isNotBlank() }.joinToString(" · "),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 2,
                )
                if (e.start_date.isNotBlank()) {
                    Text("Starts ${Formats.date(e.start_date)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
            if (e.status.isNotBlank() && e.status != "active") {
                StatusPill(Formats.titleCase(e.status), PillTone.Warn)
            } else {
                StatusPill("Active", PillTone.Good)
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun EmployeeCreateScreen(
    app: AppContainer,
    onBack: () -> Unit,
    onCreated: (String) -> Unit = {},
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var firstName by rememberSaveable { mutableStateOf("") }
    var lastName by rememberSaveable { mutableStateOf("") }
    var email by rememberSaveable { mutableStateOf("") }
    var jobTitle by rememberSaveable { mutableStateOf("") }
    var startDate by rememberSaveable { mutableStateOf(java.time.LocalDate.now().toString()) }
    var nationality by rememberSaveable { mutableStateOf("") }
    var dateOfBirth by rememberSaveable { mutableStateOf("") }
    var showStart by remember { mutableStateOf(false) }
    var showDob by remember { mutableStateOf(false) }
    var workerType by rememberSaveable { mutableStateOf("employee") }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
        EmpScreenTop(title = "New employee", subtitle = "Add a person to this organization", onBack = onBack)
        Spacer(Modifier.height(8.dp))
        if (error.isNotBlank()) { ErrorBanner(error); Spacer(Modifier.height(12.dp)) }
        FlowCard {
            FlowTextField(value = firstName, onValueChange = { firstName = it; error = "" }, label = "First name", enabled = !busy)
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = lastName, onValueChange = { lastName = it; error = "" }, label = "Last name", enabled = !busy)
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = email, onValueChange = { email = it; error = "" }, label = "Email", enabled = !busy, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email))
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = jobTitle, onValueChange = { jobTitle = it; error = "" }, label = "Job title", enabled = !busy)
            Spacer(Modifier.height(12.dp))
            OutlinedButton(onClick = { showStart = true }, enabled = !busy, modifier = Modifier.fillMaxWidth()) {
                Text("Start date: $startDate")
            }
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = nationality, onValueChange = { nationality = it; error = "" }, label = "Nationality", enabled = !busy)
            Spacer(Modifier.height(12.dp))
            OutlinedButton(onClick = { showDob = true }, enabled = !busy, modifier = Modifier.fillMaxWidth()) {
                Text(if (dateOfBirth.isBlank()) "Date of birth (optional)" else "Date of birth: $dateOfBirth")
            }
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = workerType, onValueChange = { workerType = it; error = "" }, label = "Worker type", enabled = !busy, placeholder = "employee, contractor, …")
        }
        Spacer(Modifier.height(18.dp))
        FlowButton(
            text = if (busy) "Creating…" else "Create employee",
            loading = busy,
            enabled = !busy,
            onClick = {
                if (firstName.trim().isBlank()) { error = "First name is required."; return@FlowButton }
                if (startDate.trim().isBlank()) { error = "Start date is required."; return@FlowButton }
                busy = true
                error = ""
                scope.launch {
                    try {
                        val e = repo.createEmployee(firstName, lastName, email, jobTitle, startDate, workerType, nationality, dateOfBirth)
                        onCreated(e.id)
                    } catch (ex: ApiException) {
                        error = ex.message
                    } catch (ex: Exception) {
                        error = "Could not create the employee. Try again."
                    } finally {
                        busy = false
                    }
                }
            },
        )
        Spacer(Modifier.height(28.dp))
    }
    if (showStart) {
        val state = rememberDatePickerState()
        DatePickerDialog(
            onDismissRequest = { showStart = false },
            confirmButton = {
                TextButton(onClick = {
                    val ms = state.selectedDateMillis
                    if (ms != null) {
                        val d = java.time.Instant.ofEpochMilli(ms).atZone(java.time.ZoneId.systemDefault()).toLocalDate()
                        startDate = d.toString()
                    }
                    showStart = false
                }) { Text("OK") }
            },
            dismissButton = { TextButton(onClick = { showStart = false }) { Text("Cancel") } },
        ) { DatePicker(state = state) }
    }
    if (showDob) {
        val state = rememberDatePickerState()
        DatePickerDialog(
            onDismissRequest = { showDob = false },
            confirmButton = {
                TextButton(onClick = {
                    val ms = state.selectedDateMillis
                    if (ms != null) {
                        val d = java.time.Instant.ofEpochMilli(ms).atZone(java.time.ZoneId.systemDefault()).toLocalDate()
                        dateOfBirth = d.toString()
                    }
                    showDob = false
                }) { Text("OK") }
            },
            dismissButton = { TextButton(onClick = { showDob = false }) { Text("Cancel") } },
        ) { DatePicker(state = state) }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun EmployeeDetailScreen(
    app: AppContainer,
    employeeId: String,
    onBack: () -> Unit,
    onOpenTaxProfile: () -> Unit = {},
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var employee by remember { mutableStateOf<Employee?>(null) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }
    var currency by remember { mutableStateOf("USD") }

    var termSheet by remember { mutableStateOf(false) }
    var termKind by remember { mutableStateOf("salary") }
    var termAmount by remember { mutableStateOf("") }
    var termFreq by remember { mutableStateOf("monthly") }
    var termFrom by remember { mutableStateOf(java.time.LocalDate.now().toString()) }
    var termBusy by remember { mutableStateOf(false) }
    var termError by remember { mutableStateOf("") }

    var terminateSheet by remember { mutableStateOf(false) }
    var endDate by remember { mutableStateOf(java.time.LocalDate.now().toString()) }
    var termReason by remember { mutableStateOf("") }
    var terminating by remember { mutableStateOf(false) }
    var terminateError by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                employee = repo.employee(employeeId)
                try { currency = repo.me().organization?.currency ?: currency } catch (_: Exception) { }
            } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
        }
    }
    LaunchedEffect(employeeId) { load() }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        EmpScreenTop(title = employee?.fullName?.ifBlank { "Employee" } ?: "Employee", subtitle = employee?.job_title.orEmpty(), onBack = onBack, onRefresh = { load() }, refreshing = refreshing)

        Column(modifier = Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            if (error.isNotBlank()) ErrorBanner(error, onRetry = { load() })
            if (notice.isNotBlank()) {
                FlowCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(notice, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                        TextButton(onClick = { notice = "" }) { Text("OK") }
                    }
                }
            }
            if (loading) {
                FlowCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } }
            } else {
                val e = employee
                if (e != null) {
                    FlowCard {
                        Text(e.fullName.ifBlank { e.email.ifBlank { "Unnamed" } }, style = MaterialTheme.typography.titleLarge)
                        if (e.employee_number.isNotBlank()) Text("Number: ${e.employee_number}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        if (e.email.isNotBlank()) Text(e.email, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        if (e.phone.isNotBlank()) Text(e.phone, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        if (e.job_title.isNotBlank()) Text(e.job_title, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        if (e.start_date.isNotBlank()) Text("Starts ${Formats.date(e.start_date)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        if (e.end_date.isNotBlank()) Text("Ends ${Formats.date(e.end_date)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        if (e.worker_type.isNotBlank()) Text("Worker type: ${e.worker_type}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        if (e.status.isNotBlank()) {
                            Spacer(Modifier.height(6.dp))
                            StatusPill(Formats.titleCase(e.status), if (e.status == "active") PillTone.Good else PillTone.Warn)
                        }
                    }

                    if (e.terms.isNotEmpty()) {
                        SectionHeader("Pay terms")
                        e.terms.forEach { t ->
                            FlowCard {
                                Text("${Formats.titleCase(t.kind)} · ${Formats.money(t.amount_cents, currency)}", style = MaterialTheme.typography.titleSmall)
                                Text(
                                    listOf(t.pay_frequency, t.effective_from).filter { it.isNotBlank() }.joinToString(" · from "),
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                                if (t.hours_per_period.isNotBlank()) Text("Hours/period: ${t.hours_per_period}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                if (t.fte.isNotBlank()) Text("FTE: ${t.fte}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                        }
                    }

                    FlowButton(text = "Add pay term", onClick = { termSheet = true })
                    Spacer(Modifier.height(4.dp))
                    FlowSecondaryButton(text = "Tax profile", onClick = onOpenTaxProfile, modifier = Modifier.fillMaxWidth())
                    Spacer(Modifier.height(4.dp))
                    FlowSecondaryButton(text = "Set active (rehire)", onClick = { scope.launch { try { repo.changeEmployeeStatus(employeeId, "active", "rehire"); load() } catch (e: ApiException) { error = e.message } } }, modifier = Modifier.fillMaxWidth())
                    Spacer(Modifier.height(4.dp))
                    FlowSecondaryButton(text = "Set on leave", onClick = { scope.launch { try { repo.changeEmployeeStatus(employeeId, "on_leave", "leave"); load() } catch (e: ApiException) { error = e.message } } }, modifier = Modifier.fillMaxWidth())
                    Spacer(Modifier.height(4.dp))

                    if (e.status != "exited") {
                        FlowSecondaryButton(
                            text = "End employment",
                            onClick = { terminateSheet = true },
                            modifier = Modifier.fillMaxWidth(),
                        )
                    } else {
                        FlowSecondaryButton(
                            text = "Restore (set active)",
                            onClick = {
                                scope.launch {
                                    try {
                                        repo.changeEmployeeStatus(employeeId, "active")
                                        notice = "Employee restored."
                                        load()
                                    } catch (ex: ApiException) { error = ex.message }
                                }
                            },
                            modifier = Modifier.fillMaxWidth(),
                        )
                    }
                }
            }
            Spacer(Modifier.height(12.dp))
        }
    }

    if (termSheet) {
        ModalBottomSheet(onDismissRequest = { if (!termBusy) termSheet = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = null) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp)) {
                Text("Add pay term", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(12.dp))
                if (termError.isNotBlank()) { ErrorBanner(termError); Spacer(Modifier.height(10.dp)) }
                FlowTextField(value = termKind, onValueChange = { termKind = it }, label = "Kind", placeholder = "salary, hourly", enabled = !termBusy)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = termAmount, onValueChange = { termAmount = it }, label = "Amount (major units)", enabled = !termBusy, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal))
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = termFreq, onValueChange = { termFreq = it }, label = "Pay frequency", placeholder = "monthly, weekly", enabled = !termBusy)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = termFrom, onValueChange = { termFrom = it }, label = "Effective from (YYYY-MM-DD)", enabled = !termBusy)
                Spacer(Modifier.height(16.dp))
                FlowButton(
                    text = if (termBusy) "Saving…" else "Save term",
                    loading = termBusy,
                    enabled = !termBusy,
                    onClick = {
                        val amt = termAmount.toDoubleOrNull()
                        if (amt == null) { termError = "Enter a valid amount."; return@FlowButton }
                        val minor = (amt * 100).toLong()
                        termBusy = true
                        termError = ""
                        scope.launch {
                            try {
                                repo.addTerm(employeeId, termKind, minor, termFreq, termFrom)
                                termSheet = false
                                notice = "Pay term added."
                                load()
                            } catch (ex: ApiException) {
                                termError = ex.message
                            } finally { termBusy = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!termBusy) termSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }

    if (terminateSheet) {
        ModalBottomSheet(onDismissRequest = { if (!terminating) terminateSheet = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = null) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp)) {
                Text("End employment", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(12.dp))
                if (terminateError.isNotBlank()) { ErrorBanner(terminateError); Spacer(Modifier.height(10.dp)) }
                FlowTextField(value = endDate, onValueChange = { endDate = it }, label = "End date (YYYY-MM-DD)", enabled = !terminating)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = termReason, onValueChange = { termReason = it }, label = "Reason", enabled = !terminating)
                Spacer(Modifier.height(16.dp))
                FlowButton(
                    text = if (terminating) "Saving…" else "End employment",
                    loading = terminating,
                    enabled = !terminating,
                    onClick = {
                        if (endDate.trim().isBlank()) { terminateError = "End date is required."; return@FlowButton }
                        terminating = true
                        terminateError = ""
                        scope.launch {
                            try {
                                repo.terminateEmployee(employeeId, endDate, termReason)
                                terminateSheet = false
                                notice = "Employment ended."
                                load()
                            } catch (ex: ApiException) {
                                terminateError = ex.message
                            } finally { terminating = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!terminating) terminateSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }
}
