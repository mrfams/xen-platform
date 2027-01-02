package com.xeem.mobile.ui.screens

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
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.BottomSheetDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.ExperimentalMaterial3Api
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
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.Period
import com.xeem.mobile.data.PeriodCheck
import com.xeem.mobile.ui.EmptyState
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemButton
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemDateField
import com.xeem.mobile.ui.XeemSecondaryButton
import com.xeem.mobile.ui.XeemTextField
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.StatusPill
import kotlinx.coroutines.launch
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun PeriodsScreen(app: AppContainer, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var items by remember { mutableStateOf<List<Period>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }

    var review by remember { mutableStateOf<Period?>(null) }
    var checks by remember { mutableStateOf<List<PeriodCheck>>(emptyList()) }
    var checksLoading by remember { mutableStateOf(false) }
    var checksError by remember { mutableStateOf("") }
    var lockBusy by remember { mutableStateOf(false) }
    var lockError by remember { mutableStateOf("") }
    var confirmForce by remember { mutableStateOf(false) }

    var reopenFor by remember { mutableStateOf<Period?>(null) }
    var reopenReason by remember { mutableStateOf("") }
    var reopenBusy by remember { mutableStateOf(false) }
    var reopenError by remember { mutableStateOf("") }

    var createOpen by remember { mutableStateOf(false) }
    var newLabel by remember { mutableStateOf("") }
    var newStart by remember { mutableStateOf(LocalDate.now().withDayOfMonth(1).toString()) }
    var newEnd by remember { mutableStateOf(LocalDate.now().withDayOfMonth(LocalDate.now().lengthOfMonth()).toString()) }
    var createBusy by remember { mutableStateOf(false) }
    var createError by remember { mutableStateOf("") }
    var showNewStart by remember { mutableStateOf(false) }
    var showNewEnd by remember { mutableStateOf(false) }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try { items = repo.periods() } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
        }
    }
    LaunchedEffect(Unit) { load() }

    fun openReview(p: Period) {
        review = p
        checks = emptyList()
        checksError = ""
        lockError = ""
        checksLoading = true
        scope.launch {
            try {
                checks = repo.periodChecklist(p.id)
            } catch (e: ApiException) {
                checksError = e.message
            } catch (_: Exception) {
                checksError = "Could not load the checklist. Try again."
            } finally {
                checksLoading = false
            }
        }
    }

    fun lockPeriod(p: Period, force: Boolean) {
        lockBusy = true
        lockError = ""
        scope.launch {
            try {
                checks = repo.periodChecklist(p.id, lock = true, force = force)
                confirmForce = false
                review = null
                notice = "Period ${p.label.ifBlank { "" }} locked.".trim()
                load()
            } catch (e: ApiException) {
                lockError = e.message
            } catch (_: Exception) {
                lockError = "Could not lock the period. Try again."
            } finally {
                lockBusy = false
            }
        }
    }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("Month close", style = MaterialTheme.typography.headlineLarge)
                Text("Review, then lock each month", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = {
                createError = ""
                newLabel = ""
                newStart = LocalDate.now().withDayOfMonth(1).toString()
                newEnd = LocalDate.now().withDayOfMonth(LocalDate.now().lengthOfMonth()).toString()
                createOpen = true
            }) {
                Icon(Icons.Rounded.Add, contentDescription = "Add period", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            IconButton(onClick = { load() }, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        if (error.isNotBlank()) {
            Column(modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) { ErrorBanner(error, onRetry = { load() }) }
        }
        if (notice.isNotBlank()) {
            Column(modifier = Modifier.padding(horizontal = 20.dp, vertical = 6.dp)) {
                XeemCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(notice, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                        TextButton(onClick = { notice = "" }) { Text("OK") }
                    }
                }
            }
        }
        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (loading) {
                item { XeemCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } } }
            } else if (items.isEmpty()) {
                item {
                    EmptyState(
                        icon = Icons.Rounded.Refresh,
                        title = "No periods yet",
                        body = "Create a month to review its checklist before you lock it.",
                        actionLabel = "Create period",
                        onAction = {
                            createError = ""
                            newLabel = ""
                            newStart = LocalDate.now().withDayOfMonth(1).toString()
                            newEnd = LocalDate.now().withDayOfMonth(LocalDate.now().lengthOfMonth()).toString()
                            createOpen = true
                        },
                    )
                }
            } else {
                items(items, key = { it.id }) { p ->
                    XeemCard(onClick = { openReview(p) }) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(p.label.ifBlank { "Period" }, style = MaterialTheme.typography.titleSmall)
                                Text("${Formats.date(p.start_date)} – ${Formats.date(p.end_date)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                            StatusPill(if (p.status == "locked") "Locked" else Formats.titleCase(p.status), if (p.status == "locked") PillTone.Good else PillTone.Neutral)
                        }
                        Spacer(Modifier.height(6.dp))
                        Text(
                            if (p.status == "locked") "Tap to view the checklist or reopen with a reason." else "Tap to review the checklist before you lock this month.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }
        }
    }

    review?.let { p ->
        val allOk = checks.isNotEmpty() && checks.all { it.ok }
        ModalBottomSheet(onDismissRequest = { if (!lockBusy) review = null }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Text(p.label.ifBlank { "Period" }, style = MaterialTheme.typography.headlineMedium)
                Text("${Formats.date(p.start_date)} – ${Formats.date(p.end_date)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                if (lockError.isNotBlank()) { ErrorBanner(lockError); Spacer(Modifier.height(10.dp)) }
                Text("Close checklist", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                Spacer(Modifier.height(8.dp))
                if (checksLoading) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                        Spacer(Modifier.width(10.dp))
                        Text("Running checks…", style = MaterialTheme.typography.bodyMedium)
                    }
                } else if (checksError.isNotBlank()) {
                    ErrorBanner(checksError)
                } else {
                    checks.forEach { c ->
                        Row(modifier = Modifier.fillMaxWidth().padding(vertical = 6.dp), verticalAlignment = Alignment.Top) {
                            Icon(
                                if (c.ok) Icons.Rounded.CheckCircle else Icons.Rounded.ErrorOutline,
                                contentDescription = null,
                                tint = if (c.ok) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.error,
                                modifier = Modifier.padding(top = 2.dp),
                            )
                            Spacer(Modifier.width(10.dp))
                            Column(modifier = Modifier.weight(1f)) {
                                Text(c.label, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.Medium)
                                if (c.detail.isNotBlank()) {
                                    Text(c.detail, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                            }
                        }
                    }
                }
                Spacer(Modifier.height(14.dp))
                if (p.status != "locked") {
                    if (!checksLoading && checks.isNotEmpty() && !allOk) {
                        Text(
                            "Some checks are not green. You can still lock this month if you are sure nothing else is missing.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        Spacer(Modifier.height(10.dp))
                    }
                    XeemButton(
                        text = if (lockBusy) "Locking…" else if (allOk) "Lock period" else "Lock anyway",
                        loading = lockBusy,
                        enabled = !lockBusy && !checksLoading && checks.isNotEmpty(),
                        onClick = {
                            if (allOk) lockPeriod(p, force = false) else confirmForce = true
                        },
                    )
                } else {
                    XeemSecondaryButton(
                        text = "Reopen period",
                        onClick = {
                            reopenReason = ""
                            reopenError = ""
                            review = null
                            reopenFor = p
                        },
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!lockBusy) review = null }, modifier = Modifier.fillMaxWidth()) { Text("Close") }
            }
        }
    }

    if (confirmForce) {
        val p = review
        AlertDialog(
            onDismissRequest = { if (!lockBusy) confirmForce = false },
            title = { Text("Lock anyway?") },
            text = { Text("Some checklist checks are not green. Locking stops new postings in this month until someone with manager access reopens it with a reason.") },
            confirmButton = {
                TextButton(
                    enabled = !lockBusy && p != null,
                    onClick = { if (p != null) lockPeriod(p, force = true) },
                ) { Text(if (lockBusy) "Locking…" else "Lock anyway") }
            },
            dismissButton = { TextButton(onClick = { if (!lockBusy) confirmForce = false }) { Text("Cancel") } },
        )
    }

    reopenFor?.let { p ->
        ModalBottomSheet(onDismissRequest = { if (!reopenBusy) reopenFor = null }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Text("Reopen ${p.label.ifBlank { "period" }}", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text("A reason is required. It is saved in the audit log, because reports already sent may change.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(14.dp))
                if (reopenError.isNotBlank()) { ErrorBanner(reopenError); Spacer(Modifier.height(10.dp)) }
                XeemTextField(
                    value = reopenReason,
                    onValueChange = { reopenReason = it; reopenError = "" },
                    label = "Reason for reopening",
                    placeholder = "For example: late vendor invoice for December",
                    enabled = !reopenBusy,
                    singleLine = false,
                    minLines = 3,
                )
                Spacer(Modifier.height(6.dp))
                Text("${reopenReason.trim().length} of 5 characters minimum", style = MaterialTheme.typography.bodySmall, color = if (reopenReason.trim().length >= 5) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.error)
                Spacer(Modifier.height(16.dp))
                XeemButton(
                    text = if (reopenBusy) "Reopening…" else "Reopen period",
                    loading = reopenBusy,
                    enabled = !reopenBusy,
                    onClick = {
                        if (reopenReason.trim().length < 5) {
                            reopenError = "Write a reason of at least 5 characters."
                            return@XeemButton
                        }
                        reopenBusy = true
                        reopenError = ""
                        scope.launch {
                            try {
                                repo.reopenPeriod(p.id, reopenReason.trim())
                                reopenFor = null
                                notice = "Period ${p.label.ifBlank { "" }} reopened.".trim()
                                load()
                            } catch (e: ApiException) {
                                reopenError = e.message
                            } catch (_: Exception) {
                                reopenError = "Could not reopen the period. Try again."
                            } finally { reopenBusy = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!reopenBusy) reopenFor = null }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
            }
        }
    }

    if (createOpen) {
        ModalBottomSheet(onDismissRequest = { if (!createBusy) createOpen = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Text("New period", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text("A period is the date range you lock at month close. Dates cannot overlap another period.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(14.dp))
                if (createError.isNotBlank()) { ErrorBanner(createError); Spacer(Modifier.height(10.dp)) }
                XeemTextField(value = newLabel, onValueChange = { newLabel = it; createError = "" }, label = "Label", placeholder = "For example 2026-01", enabled = !createBusy)
                Spacer(Modifier.height(12.dp))
                XeemDateField(label = "Start date", value = newStart, onClick = { showNewStart = true }, enabled = !createBusy)
                Spacer(Modifier.height(12.dp))
                XeemDateField(label = "End date", value = newEnd, onClick = { showNewEnd = true }, enabled = !createBusy)
                Spacer(Modifier.height(16.dp))
                XeemButton(
                    text = if (createBusy) "Creating…" else "Create period",
                    loading = createBusy,
                    enabled = !createBusy,
                    onClick = {
                        if (newLabel.trim().isBlank()) { createError = "Enter a label."; return@XeemButton }
                        if (newStart.isBlank() || newEnd.isBlank()) { createError = "Choose a start and end date."; return@XeemButton }
                        if (newEnd < newStart) { createError = "The end date must be on or after the start date."; return@XeemButton }
                        createBusy = true
                        createError = ""
                        scope.launch {
                            try {
                                repo.createPeriod(newLabel, newStart, newEnd)
                                createOpen = false
                                notice = "Period created."
                                load()
                            } catch (e: ApiException) {
                                createError = e.message
                            } catch (_: Exception) {
                                createError = "Could not create the period. Try again."
                            } finally { createBusy = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!createBusy) createOpen = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
            }
        }
    }

    if (showNewStart) {
        val state = rememberDatePickerState()
        DatePickerDialog(
            onDismissRequest = { showNewStart = false },
            confirmButton = {
                TextButton(onClick = {
                    state.selectedDateMillis?.let { ms ->
                        val d = Instant.ofEpochMilli(ms).atZone(ZoneId.systemDefault()).toLocalDate()
                        newStart = d.toString()
                        if (newLabel.isBlank()) newLabel = d.toString().take(7)
                        if (newEnd.isBlank() || newEnd < newStart) newEnd = d.withDayOfMonth(d.lengthOfMonth()).toString()
                    }
                    showNewStart = false
                }) { Text("OK") }
            },
            dismissButton = { TextButton(onClick = { showNewStart = false }) { Text("Cancel") } },
        ) { DatePicker(state = state) }
    }
    if (showNewEnd) {
        val state = rememberDatePickerState()
        DatePickerDialog(
            onDismissRequest = { showNewEnd = false },
            confirmButton = {
                TextButton(onClick = {
                    state.selectedDateMillis?.let { ms ->
                        newEnd = Instant.ofEpochMilli(ms).atZone(ZoneId.systemDefault()).toLocalDate().toString()
                    }
                    showNewEnd = false
                }) { Text("OK") }
            },
            dismissButton = { TextButton(onClick = { showNewEnd = false }) { Text("Cancel") } },
        ) { DatePicker(state = state) }
    }
}
