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
import androidx.compose.material3.BottomSheetDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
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
import com.flow.mobile.data.RefCountry
import com.flow.mobile.data.WorkerType
import com.flow.mobile.ui.DividerLine
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowDateField
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.FlowSelect
import com.flow.mobile.ui.FlowTextField
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.InitialsAvatar
import com.flow.mobile.ui.KeyValueRow
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.SectionHeader
import com.flow.mobile.ui.SelectOption
import com.flow.mobile.ui.StatusPill
import kotlinx.coroutines.launch
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

private val employeeStatuses = listOf("" to "All", "active" to "Active", "probation" to "Probation", "suspended" to "Suspended", "exited" to "Exited")

private fun fallbackWorkerTypes(): List<WorkerType> = listOf(
    WorkerType(code = "employee", name = "Employee"),
    WorkerType(code = "contractor", name = "Contractor"),
    WorkerType(code = "intern", name = "Intern"),
    WorkerType(code = "part_time", name = "Part-time"),
    WorkerType(code = "volunteer", name = "Volunteer"),
)

private fun slugCode(name: String): String {
    val s = name.trim().lowercase().replace(Regex("[^a-z0-9]+"), "_").trim('_').take(40)
    return s.ifBlank { "type" }
}

private fun millisToDate(ms: Long): String =
    Instant.ofEpochMilli(ms).atZone(ZoneId.systemDefault()).toLocalDate().toString()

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
    var startDate by rememberSaveable { mutableStateOf(LocalDate.now().toString()) }
    var nationality by rememberSaveable { mutableStateOf("") }
    var dateOfBirth by rememberSaveable { mutableStateOf("") }
    var showStart by remember { mutableStateOf(false) }
    var showDob by remember { mutableStateOf(false) }
    var workerType by rememberSaveable { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }

    var countries by remember { mutableStateOf<List<RefCountry>>(emptyList()) }
    var workerTypes by remember { mutableStateOf<List<WorkerType>>(fallbackWorkerTypes()) }
    var refError by remember { mutableStateOf("") }
    var addTypeOpen by remember { mutableStateOf(false) }
    var newTypeName by remember { mutableStateOf("") }
    var newTypeCode by remember { mutableStateOf("") }
    var typeBusy by remember { mutableStateOf(false) }
    var typeError by remember { mutableStateOf("") }

    LaunchedEffect(Unit) {
        try { countries = repo.reference().countries; refError = "" } catch (_: Exception) {
            refError = "Could not load the country list. Check your connection and try again."
        }
        try { workerTypes = repo.workerTypes() } catch (_: Exception) { workerTypes = fallbackWorkerTypes() }
        if (workerType.isBlank() || workerTypes.none { it.code == workerType }) {
            workerType = workerTypes.firstOrNull { it.code == "employee" }?.code ?: workerTypes.firstOrNull()?.code.orEmpty()
        }
    }

    val countryOptions = countries.sortedBy { it.name }.map { SelectOption(it.code, it.name, it.code) }
    val workerOptions = workerTypes.sortedBy { it.name }.map { SelectOption(it.code, it.name) }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
        EmpScreenTop(title = "New employee", subtitle = "Add a person to this organization", onBack = onBack)
        Spacer(Modifier.height(8.dp))
        if (error.isNotBlank()) { ErrorBanner(error); Spacer(Modifier.height(12.dp)) }

        SectionHeader("Personal details")
        FlowCard {
            FlowTextField(value = firstName, onValueChange = { firstName = it; error = "" }, label = "First name", enabled = !busy)
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = lastName, onValueChange = { lastName = it; error = "" }, label = "Last name", enabled = !busy)
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = email, onValueChange = { email = it; error = "" }, label = "Email", enabled = !busy, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email))
            Spacer(Modifier.height(12.dp))
            FlowSelect(
                label = "Nationality",
                value = nationality,
                options = countryOptions,
                onPick = { nationality = it; error = "" },
                placeholder = if (refError.isNotBlank()) "Country list unavailable" else "Choose a country",
                enabled = !busy && countryOptions.isNotEmpty(),
                searchable = true,
            )
            if (refError.isNotBlank()) {
                Spacer(Modifier.height(4.dp))
                Text(refError, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.error)
            }
            Spacer(Modifier.height(12.dp))
            FlowDateField(label = "Date of birth (optional)", value = dateOfBirth, onClick = { showDob = true }, enabled = !busy)
        }

        Spacer(Modifier.height(14.dp))
        SectionHeader("Job")
        FlowCard {
            FlowTextField(value = jobTitle, onValueChange = { jobTitle = it; error = "" }, label = "Job title", enabled = !busy)
            Spacer(Modifier.height(12.dp))
            FlowDateField(label = "Start date", value = startDate, onClick = { showStart = true }, enabled = !busy)
            Spacer(Modifier.height(12.dp))
            FlowSelect(
                label = "Worker type",
                value = workerType,
                options = workerOptions,
                onPick = { workerType = it; error = "" },
                enabled = !busy,
                placeholder = "Choose a worker type",
                createLabel = "Add a new worker type",
                onCreate = { typed ->
                    newTypeName = typed
                    newTypeCode = slugCode(typed)
                    typeError = ""
                    addTypeOpen = true
                },
            )
        }
        Spacer(Modifier.height(18.dp))
        FlowButton(
            text = if (busy) "Creating…" else "Create employee",
            loading = busy,
            enabled = !busy,
            onClick = {
                if (firstName.trim().isBlank()) { error = "First name is required."; return@FlowButton }
                if (startDate.trim().isBlank()) { error = "Start date is required."; return@FlowButton }
                if (workerType.isBlank()) { error = "Choose a worker type."; return@FlowButton }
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

    if (addTypeOpen) {
        AlertDialog(
            onDismissRequest = { if (!typeBusy) addTypeOpen = false },
            title = { Text("New worker type") },
            text = {
                Column {
                    FlowTextField(value = newTypeName, onValueChange = { newTypeName = it; if (typeError.isNotBlank()) typeError = "" }, label = "Name", placeholder = "Apprentice", enabled = !typeBusy)
                    Spacer(Modifier.height(4.dp))
                    Text("The code is generated by the system from the name.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    if (typeError.isNotBlank()) {
                        Spacer(Modifier.height(8.dp))
                        Text(typeError, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                    }
                }
            },
            confirmButton = {
                TextButton(
                    enabled = !typeBusy,
                    onClick = {
                        if (newTypeName.trim().isBlank()) { typeError = "Enter a name."; return@TextButton }
                        typeBusy = true
                        typeError = ""
                        scope.launch {
                            try {
                                val created = repo.createWorkerType(newTypeName)
                                workerTypes = (workerTypes.filter { it.code != created.code } + created).sortedBy { it.name }
                                workerType = created.code
                                addTypeOpen = false
                            } catch (ex: ApiException) {
                                typeError = ex.message
                            } catch (_: Exception) {
                                typeError = "Could not save the worker type. Try again."
                            } finally {
                                typeBusy = false
                            }
                        }
                    },
                ) { Text(if (typeBusy) "Saving…" else "Add worker type") }
            },
            dismissButton = { TextButton(onClick = { if (!typeBusy) addTypeOpen = false }) { Text("Cancel") } },
        )
    }

    if (showStart) {
        val state = rememberDatePickerState()
        DatePickerDialog(
            onDismissRequest = { showStart = false },
            confirmButton = {
                TextButton(onClick = {
                    state.selectedDateMillis?.let { startDate = millisToDate(it) }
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
                    state.selectedDateMillis?.let { dateOfBirth = millisToDate(it) }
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
    var currency by remember { mutableStateOf("") }
    var countries by remember { mutableStateOf<List<RefCountry>>(emptyList()) }
    var workerTypes by remember { mutableStateOf<List<WorkerType>>(fallbackWorkerTypes()) }

    // Edit details
    var editSheet by remember { mutableStateOf(false) }
    var editJobTitle by remember { mutableStateOf("") }
    var editEmail by remember { mutableStateOf("") }
    var editPhone by remember { mutableStateOf("") }
    var editWorkerType by remember { mutableStateOf("") }
    var editNationality by remember { mutableStateOf("") }
    var editDob by remember { mutableStateOf("") }
    var editSaving by remember { mutableStateOf(false) }
    var editError by remember { mutableStateOf("") }
    var showEditDob by remember { mutableStateOf(false) }

    // Add pay term
    var termSheet by remember { mutableStateOf(false) }
    var termKind by remember { mutableStateOf("salary") }
    var termAmount by remember { mutableStateOf("") }
    var termFreq by remember { mutableStateOf("monthly") }
    var termCustomFreq by remember { mutableStateOf("") }
    var termFrom by remember { mutableStateOf(LocalDate.now().toString()) }
    var termHours by remember { mutableStateOf("") }
    var termFte by remember { mutableStateOf("") }
    var termBusy by remember { mutableStateOf(false) }
    var termError by remember { mutableStateOf("") }
    var showTermFrom by remember { mutableStateOf(false) }

    // Status change
    var statusSheet by remember { mutableStateOf(false) }
    var statusBusy by remember { mutableStateOf(false) }
    var statusError by remember { mutableStateOf("") }

    // End employment
    var terminateSheet by remember { mutableStateOf(false) }
    var endDate by remember { mutableStateOf(LocalDate.now().toString()) }
    var termReason by remember { mutableStateOf("") }
    var terminating by remember { mutableStateOf(false) }
    var terminateError by remember { mutableStateOf("") }
    var showEndDate by remember { mutableStateOf(false) }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                employee = repo.employee(employeeId)
                try { currency = repo.me().organization?.currency.orEmpty() } catch (_: Exception) { }
            } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
        }
    }
    LaunchedEffect(employeeId) {
        load()
        try { countries = repo.reference().countries } catch (_: Exception) { }
        try { workerTypes = repo.workerTypes() } catch (_: Exception) { workerTypes = fallbackWorkerTypes() }
    }

    val countryOptions = countries.sortedBy { it.name }.map { SelectOption(it.code, it.name, it.code) }
    val workerOptions = workerTypes.sortedBy { it.name }.map { SelectOption(it.code, it.name) }
    val kindOptions = listOf(SelectOption("salary", "Salary", "Fixed pay per year or period"), SelectOption("hourly", "Hourly", "Pay for hours worked"))
    val freqOptions = listOf(
        SelectOption("monthly", "Monthly"),
        SelectOption("semimonthly", "Twice a month"),
        SelectOption("biweekly", "Every two weeks"),
        SelectOption("weekly", "Weekly"),
        SelectOption("custom", "Custom (advanced)"),
    )

    fun openEdit(e: Employee) {
        editJobTitle = e.job_title
        editEmail = e.email
        editPhone = e.phone
        editWorkerType = e.worker_type
        editNationality = e.nationality
        editDob = e.date_of_birth
        editError = ""
        editSheet = true
    }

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
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            InitialsAvatar(text = Formats.initials(e.first_name, e.last_name), size = 52)
                            Spacer(Modifier.width(14.dp))
                            Column(modifier = Modifier.weight(1f)) {
                                Text(e.fullName.ifBlank { "Unnamed" }, style = MaterialTheme.typography.titleLarge)
                                if (e.job_title.isNotBlank()) {
                                    Text(e.job_title, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                                if (e.employee_number.isNotBlank()) {
                                    Text("Employee ${e.employee_number}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                            }
                            StatusPill(Formats.titleCase(e.status.ifBlank { "active" }), if (e.status == "active") PillTone.Good else PillTone.Warn)
                        }
                    }

                    SectionHeader("Details", actionLabel = "Edit", onAction = { openEdit(e) })
                    FlowCard {
                        KeyValueRow("Email", e.email.ifBlank { "Not set" })
                        DividerLine()
                        KeyValueRow("Phone", e.phone.ifBlank { "Not set" })
                        DividerLine()
                        KeyValueRow("Start date", Formats.date(e.start_date).ifBlank { "—" })
                        if (e.end_date.isNotBlank()) {
                            DividerLine()
                            KeyValueRow("End date", Formats.date(e.end_date))
                        }
                        DividerLine()
                        KeyValueRow("Worker type", workerTypes.firstOrNull { it.code == e.worker_type }?.name ?: Formats.titleCase(e.worker_type).ifBlank { "Not set" })
                        DividerLine()
                        KeyValueRow("Nationality", countries.firstOrNull { it.code == e.nationality }?.name ?: e.nationality.ifBlank { "Not set" })
                        DividerLine()
                        KeyValueRow("Date of birth", Formats.date(e.date_of_birth).ifBlank { "Not set" })
                    }

                    SectionHeader("Pay terms", actionLabel = "Add", onAction = {
                        termError = ""
                        termKind = "salary"
                        termAmount = ""
                        termFreq = "monthly"
                        termCustomFreq = ""
                        termFrom = LocalDate.now().toString()
                        termHours = ""
                        termFte = ""
                        termSheet = true
                    })
                    if (e.terms.isEmpty()) {
                        FlowCard {
                            Text("No pay terms yet.", style = MaterialTheme.typography.titleSmall)
                            Spacer(Modifier.height(4.dp))
                            Text("Add a salary or hourly rate before you run payroll.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                    } else {
                        e.terms.forEach { t ->
                            FlowCard {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text("${Formats.titleCase(t.kind)} · ${Formats.money(t.amount_cents, currency.ifBlank { null })}", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                                        Text(
                                            "${t.pay_frequency.replace('_', ' ')} · from ${Formats.date(t.effective_from)}",
                                            style = MaterialTheme.typography.bodySmall,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                                        )
                                        if (t.hours_per_period.isNotBlank()) Text("Hours per period: ${t.hours_per_period}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                        if (t.fte.isNotBlank()) Text("FTE: ${t.fte}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                    }
                                    StatusPill(Formats.titleCase(t.kind), PillTone.Accent)
                                }
                            }
                        }
                        FlowSecondaryButton(text = "Add another pay term", onClick = { termSheet = true }, modifier = Modifier.fillMaxWidth())
                    }

                    SectionHeader("Tax")
                    FlowCard {
                        Text("Tax profile", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                        Spacer(Modifier.height(4.dp))
                        Text(
                            "Controls how much tax is withheld from this person's pay. Most people keep the default until payroll or an accountant asks for a change.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        Spacer(Modifier.height(10.dp))
                        FlowSecondaryButton(text = "Open tax profile", onClick = onOpenTaxProfile, modifier = Modifier.fillMaxWidth())
                    }

                    SectionHeader("Employment status")
                    FlowCard {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Text("Current status", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.weight(1f))
                            StatusPill(Formats.titleCase(e.status.ifBlank { "active" }), if (e.status == "active") PillTone.Good else PillTone.Warn)
                        }
                        Spacer(Modifier.height(6.dp))
                        Text(
                            when (e.status) {
                                "active" -> "Working now."
                                "probation" -> "Working, in the probation period."
                                "on_leave" -> "Still employed, not working right now."
                                "suspended" -> "Work and access are paused."
                                "exited" -> "No longer employed."
                                "terminated" -> "Employment ended with an end date."
                                else -> "Change the status when the working situation changes."
                            },
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        Spacer(Modifier.height(12.dp))
                        FlowSecondaryButton(text = "Change employment status", onClick = { statusError = ""; statusSheet = true }, modifier = Modifier.fillMaxWidth())
                        if (e.status != "exited" && e.status != "terminated") {
                            Spacer(Modifier.height(8.dp))
                            FlowSecondaryButton(
                                text = "End employment",
                                onClick = {
                                    endDate = LocalDate.now().toString()
                                    termReason = ""
                                    terminateError = ""
                                    terminateSheet = true
                                },
                                modifier = Modifier.fillMaxWidth(),
                            )
                        }
                    }
                }
            }
            Spacer(Modifier.height(16.dp))
        }
    }

    if (editSheet) {
        ModalBottomSheet(onDismissRequest = { if (!editSaving) editSheet = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Text("Edit details", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(12.dp))
                if (editError.isNotBlank()) { ErrorBanner(editError); Spacer(Modifier.height(10.dp)) }
                FlowTextField(value = editJobTitle, onValueChange = { editJobTitle = it; editError = "" }, label = "Job title", enabled = !editSaving)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = editEmail, onValueChange = { editEmail = it; editError = "" }, label = "Email", enabled = !editSaving, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email))
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = editPhone, onValueChange = { editPhone = it; editError = "" }, label = "Phone", enabled = !editSaving, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone))
                Spacer(Modifier.height(12.dp))
                FlowSelect(label = "Worker type", value = editWorkerType, options = workerOptions, onPick = { editWorkerType = it; editError = "" }, enabled = !editSaving)
                Spacer(Modifier.height(12.dp))
                FlowSelect(label = "Nationality", value = editNationality, options = countryOptions, onPick = { editNationality = it; editError = "" }, placeholder = "Choose a country", enabled = !editSaving && countryOptions.isNotEmpty(), searchable = true)
                Spacer(Modifier.height(12.dp))
                FlowDateField(label = "Date of birth", value = editDob, onClick = { showEditDob = true }, enabled = !editSaving)
                Spacer(Modifier.height(16.dp))
                FlowButton(
                    text = if (editSaving) "Saving…" else "Save changes",
                    loading = editSaving,
                    enabled = !editSaving,
                    onClick = {
                        editSaving = true
                        editError = ""
                        scope.launch {
                            try {
                                repo.updateEmployee(employeeId, mapOf(
                                    "job_title" to editJobTitle.trim(),
                                    "email" to editEmail.trim(),
                                    "phone" to editPhone.trim(),
                                    "worker_type" to editWorkerType.trim(),
                                    "nationality" to editNationality.trim(),
                                    "date_of_birth" to editDob.trim(),
                                ))
                                editSheet = false
                                notice = "Employee details saved."
                                load()
                            } catch (ex: ApiException) {
                                editError = ex.message
                            } catch (_: Exception) {
                                editError = "Could not save changes. Try again."
                            } finally { editSaving = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!editSaving) editSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
            }
        }
    }

    if (termSheet) {
        ModalBottomSheet(onDismissRequest = { if (!termBusy) termSheet = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Text("Add pay term", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text("A pay term sets how much this person earns and how often they are paid.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                if (termError.isNotBlank()) { ErrorBanner(termError); Spacer(Modifier.height(10.dp)) }
                FlowSelect(label = "Pay type", value = termKind, options = kindOptions, onPick = { termKind = it; termError = "" }, enabled = !termBusy)
                Spacer(Modifier.height(12.dp))
                FlowTextField(
                    value = termAmount,
                    onValueChange = { termAmount = it; termError = "" },
                    label = "Amount${if (currency.isNotBlank()) " ($currency)" else ""}",
                    placeholder = "0.00",
                    enabled = !termBusy,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                )
                Spacer(Modifier.height(12.dp))
                FlowSelect(label = "Pay frequency", value = termFreq, options = freqOptions, onPick = { termFreq = it; termError = "" }, enabled = !termBusy)
                if (termFreq == "custom") {
                    Spacer(Modifier.height(8.dp))
                    FlowTextField(value = termCustomFreq, onValueChange = { termCustomFreq = it; termError = "" }, label = "Custom frequency", placeholder = "every:14:days", enabled = !termBusy)
                    Spacer(Modifier.height(4.dp))
                    Text("Format: every:N:days or every:N:weeks (N = 1..365 days or 1..52 weeks).", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
                Spacer(Modifier.height(12.dp))
                FlowDateField(label = "Effective from", value = termFrom, onClick = { showTermFrom = true }, enabled = !termBusy)
                if (termKind == "hourly") {
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(value = termHours, onValueChange = { termHours = it }, label = "Hours per period (optional)", enabled = !termBusy, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal))
                }
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = termFte, onValueChange = { termFte = it }, label = "FTE (optional, default 1)", enabled = !termBusy, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal))
                Spacer(Modifier.height(16.dp))
                FlowButton(
                    text = if (termBusy) "Saving…" else "Save pay term",
                    loading = termBusy,
                    enabled = !termBusy,
                    onClick = {
                        if (termAmount.trim().isBlank() || termAmount.toDoubleOrNull() == null) { termError = "Enter a valid amount."; return@FlowButton }
                        val minor = Formats.minorFromMajor(termAmount, currency.ifBlank { null })
                        if (minor < 0) { termError = "Enter a valid amount."; return@FlowButton }
                        termBusy = true
                        termError = ""
                        scope.launch {
                            try {
                                val freqToSave = if (termFreq == "custom") termCustomFreq.trim() else termFreq
                                repo.addTerm(employeeId, termKind, minor, freqToSave, termFrom, termHours, termFte)
                                termSheet = false
                                notice = "Pay term added."
                                load()
                            } catch (ex: ApiException) {
                                termError = ex.message
                            } catch (_: Exception) {
                                termError = "Could not save the pay term. Try again."
                            } finally { termBusy = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!termBusy) termSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
            }
        }
    }

    if (statusSheet) {
        val cur = employee?.status.orEmpty()
        val moves = when (cur) {
            "active" -> listOf(
                Triple("on_leave", "Put on leave", "Still employed, but not working for now. Pay and leave rules still apply."),
                Triple("suspended", "Suspend", "Pause work and access. Use only during an investigation."),
            )
            "probation" -> listOf(Triple("active", "Make active", "Passed probation and now a full active employee."))
            "on_leave" -> listOf(Triple("active", "Return to active", "Back at work from leave."))
            "suspended" -> listOf(Triple("active", "Return to active", "Lift the suspension and go back to work."))
            "exited", "terminated" -> listOf(Triple("active", "Rehire (set active)", "Start a new period of employment. The old end date is cleared."))
            else -> listOf(Triple("active", "Set active", "Make this person an active employee."))
        }
        ModalBottomSheet(onDismissRequest = { if (!statusBusy) statusSheet = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Text("Change employment status", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text("Choose what happened. Flow records the change in the history.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                if (statusError.isNotBlank()) { ErrorBanner(statusError); Spacer(Modifier.height(10.dp)) }
                moves.forEach { (target, label, desc) ->
                    FlowCard(
                        modifier = Modifier.padding(bottom = 10.dp),
                        onClick = {
                            if (!statusBusy) {
                                statusBusy = true
                                statusError = ""
                                scope.launch {
                                    try {
                                        repo.changeEmployeeStatus(employeeId, target, desc)
                                        statusSheet = false
                                        notice = "Status changed to ${Formats.titleCase(target.replace('_', ' '))}."
                                        load()
                                    } catch (ex: ApiException) {
                                        statusError = ex.message
                                    } catch (_: Exception) {
                                        statusError = "Could not change the status. Try again."
                                    } finally { statusBusy = false }
                                }
                            }
                        },
                    ) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(label, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                                Spacer(Modifier.height(2.dp))
                                Text(desc, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                            if (statusBusy) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                        }
                    }
                }
                TextButton(onClick = { if (!statusBusy) statusSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
            }
        }
    }

    if (terminateSheet) {
        ModalBottomSheet(onDismissRequest = { if (!terminating) terminateSheet = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Text("End employment", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text("The person is marked as exited on the end date. You can rehire later.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                if (terminateError.isNotBlank()) { ErrorBanner(terminateError); Spacer(Modifier.height(10.dp)) }
                FlowDateField(label = "End date", value = endDate, onClick = { showEndDate = true }, enabled = !terminating)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = termReason, onValueChange = { termReason = it; terminateError = "" }, label = "Reason (optional)", enabled = !terminating, singleLine = false, minLines = 2)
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
                            } catch (_: Exception) {
                                terminateError = "Could not end employment. Try again."
                            } finally { terminating = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!terminating) terminateSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
            }
        }
    }

    if (showEditDob) {
        val state = rememberDatePickerState()
        DatePickerDialog(
            onDismissRequest = { showEditDob = false },
            confirmButton = { TextButton(onClick = { state.selectedDateMillis?.let { editDob = millisToDate(it) }; showEditDob = false }) { Text("OK") } },
            dismissButton = { TextButton(onClick = { showEditDob = false }) { Text("Cancel") } },
        ) { DatePicker(state = state) }
    }
    if (showTermFrom) {
        val state = rememberDatePickerState()
        DatePickerDialog(
            onDismissRequest = { showTermFrom = false },
            confirmButton = { TextButton(onClick = { state.selectedDateMillis?.let { termFrom = millisToDate(it) }; showTermFrom = false }) { Text("OK") } },
            dismissButton = { TextButton(onClick = { showTermFrom = false }) { Text("Cancel") } },
        ) { DatePicker(state = state) }
    }
    if (showEndDate) {
        val state = rememberDatePickerState()
        DatePickerDialog(
            onDismissRequest = { showEndDate = false },
            confirmButton = { TextButton(onClick = { state.selectedDateMillis?.let { endDate = millisToDate(it) }; showEndDate = false }) { Text("OK") } },
            dismissButton = { TextButton(onClick = { showEndDate = false }) { Text("Cancel") } },
        ) { DatePicker(state = state) }
    }
}
