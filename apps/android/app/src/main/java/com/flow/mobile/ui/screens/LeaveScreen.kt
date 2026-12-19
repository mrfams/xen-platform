package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.CalendarMonth
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.Button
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
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.LeaveBalance
import com.flow.mobile.data.LeaveRequest
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.SectionHeader
import com.flow.mobile.ui.StatusPill
import com.flow.mobile.ui.main.MainViewModel
import com.flow.mobile.ui.main.WaitingKind
import kotlinx.coroutines.launch
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneOffset
import java.time.temporal.ChronoUnit

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LeaveScreen(app: AppContainer, onBack: () -> Unit) {
    val vm: MainViewModel = viewModel(
        factory = viewModelFactory { initializer { MainViewModel(app) } },
    )
    val state by vm.state.collectAsState()
    val scope = rememberCoroutineScope()
    var sheetOpen by rememberSaveable { mutableStateOf(false) }
    var leaveType by rememberSaveable { mutableStateOf("") }
    var startDate by rememberSaveable { mutableStateOf("") }
    var endDate by rememberSaveable { mutableStateOf("") }
    var dateTarget by remember { mutableIntStateOf(0) }
    var submitting by remember { mutableStateOf(false) }
    var formError by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }
    var decidingId by remember { mutableStateOf("") }
    val sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)

    val types = state.leaveTypes.ifEmpty {
        listOf(
            com.flow.mobile.data.LeaveType(code = "pto", name = "PTO"),
            com.flow.mobile.data.LeaveType(code = "sick", name = "Sick leave"),
            com.flow.mobile.data.LeaveType(code = "annual", name = "Annual leave"),
            com.flow.mobile.data.LeaveType(code = "unpaid", name = "Unpaid leave"),
        )
    }
    val selectedType = leaveType.ifBlank { types.firstOrNull()?.code.orEmpty() }
    val pendingTeam = state.waiting.filter { it.kind == WaitingKind.LEAVE }

    fun openSheet() {
        formError = ""
        startDate = LocalDate.now().toString()
        endDate = LocalDate.now().toString()
        scope.launch { sheetState.show() }
        sheetOpen = true
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .statusBarsPadding(),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("Leave", style = MaterialTheme.typography.headlineLarge)
                Text(
                    "Balances, requests and approvals",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (state.refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = { vm.refresh() }, enabled = !state.refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }

        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            if (state.error.isNotBlank()) item { ErrorBanner(state.error, onRetry = { vm.refresh() }) }
            if (notice.isNotBlank()) {
                item {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clip(MaterialTheme.shapes.medium)
                            .background(Color(0xFFE1F3E6))
                            .padding(horizontal = 14.dp, vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Text(notice, style = MaterialTheme.typography.bodySmall, color = Color(0xFF17603A), modifier = Modifier.weight(1f))
                        TextButton(onClick = { notice = "" }) { Text("OK") }
                    }
                }
            }

            item {
                FlowButton(
                    text = "Request leave",
                    onClick = { openSheet() },
                    icon = Icons.Rounded.Add,
                    enabled = state.selfLoaded && !state.employee?.id.isNullOrBlank(),
                )
            }
            if (state.selfLoaded && state.employee?.id.isNullOrBlank()) {
                item {
                    FlowCard {
                        Text("Your login is not linked to a staff record yet", style = MaterialTheme.typography.titleSmall)
                        Spacer(Modifier.height(4.dp))
                        Text(
                            "Ask your HR admin to link your login to your employee record. After that you can request leave and see balances here.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }

            item { SectionHeader("Balances") }
            if (state.balances.isEmpty()) {
                item {
                    FlowCard {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Rounded.CalendarMonth, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(20.dp))
                            Spacer(Modifier.width(10.dp))
                            Text(
                                "No leave balances for this year yet.",
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }
            } else {
                items(state.balances.size) { i -> BalanceCard(state.balances[i]) }
            }

            item { SectionHeader("My requests") }
            if (state.leaveRequests.isEmpty()) {
                item {
                    FlowCard {
                        Text(
                            "You have not requested leave yet. Tap Request leave to pick your dates.",
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            } else {
                items(state.leaveRequests.size) { i -> LeaveRow(state.leaveRequests[i]) }
            }

            if (state.isManager) {
                item { SectionHeader("Team requests") }
                if (pendingTeam.isEmpty()) {
                    item {
                        FlowCard {
                            Text(
                                "Nothing waiting for your decision.",
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                } else {
                    items(pendingTeam.size) { i ->
                        val item = pendingTeam[i]
                        FlowCard {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(
                                        item.employeeName.ifBlank { "Team member" },
                                        style = MaterialTheme.typography.titleSmall,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                    )
                                    Spacer(Modifier.height(2.dp))
                                    Text(
                                        "${leaveKindLabel(item.leave?.kind.orEmpty())} · ${Formats.dateRange(item.leave?.start_date, item.leave?.end_date)}",
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    )
                                }
                                StatusPill("Pending", PillTone.Warn)
                            }
                            Spacer(Modifier.height(12.dp))
                            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                FlowSecondaryButton(
                                    text = "Reject",
                                    onClick = {
                                        decidingId = item.id
                                        vm.decideLeave(item.id, false) { err ->
                                            decidingId = ""
                                            if (err != null) notice = err
                                        }
                                    },
                                    modifier = Modifier.weight(1f),
                                    loading = decidingId == item.id,
                                )
                                FlowButton(
                                    text = "Approve",
                                    onClick = {
                                        decidingId = item.id
                                        vm.decideLeave(item.id, true) { err ->
                                            decidingId = ""
                                            if (err == null) notice = "Leave approved for ${item.employeeName.ifBlank { "the team member" }}."
                                        }
                                    },
                                    modifier = Modifier.weight(1f),
                                    loading = decidingId == item.id,
                                )
                            }
                        }
                    }
                }
            }
        }
    }

    if (sheetOpen) {
        ModalBottomSheet(
            onDismissRequest = { if (!submitting) sheetOpen = false },
            sheetState = sheetState,
            containerColor = MaterialTheme.colorScheme.surface,
            dragHandle = null,
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .navigationBarsPadding()
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 20.dp, vertical = 18.dp),
            ) {
                Text("Request leave", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text(
                    "Pick the type and dates. Your manager gets it in Waiting.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(16.dp))
                Text("Leave type", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(8.dp))
                Row(
                    modifier = Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    types.forEach { t ->
                        val selected = selectedType == t.code
                        FilterChip(
                            selected = selected,
                            onClick = { leaveType = t.code },
                            label = { Text(t.name.ifBlank { leaveKindLabel(t.code) }) },
                            shape = RoundedCornerShape(999.dp),
                            colors = FilterChipDefaults.filterChipColors(
                                selectedContainerColor = MaterialTheme.colorScheme.primary,
                                selectedLabelColor = MaterialTheme.colorScheme.onPrimary,
                            ),
                            border = FilterChipDefaults.filterChipBorder(
                                enabled = true,
                                selected = selected,
                                borderColor = MaterialTheme.colorScheme.outlineVariant,
                            ),
                        )
                    }
                }
                Spacer(Modifier.height(16.dp))
                Text("Dates", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(8.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    DateField(
                        modifier = Modifier.weight(1f),
                        label = "Start date",
                        value = startDate,
                        onClick = { dateTarget = 1 },
                    )
                    DateField(
                        modifier = Modifier.weight(1f),
                        label = "End date",
                        value = endDate,
                        onClick = { dateTarget = 2 },
                    )
                }
                val days = daysBetween(startDate, endDate)
                if (days > 0) {
                    Spacer(Modifier.height(10.dp))
                    Text(
                        "$days calendar day${if (days == 1L) "" else "s"} requested",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                if (formError.isNotBlank()) {
                    Spacer(Modifier.height(12.dp))
                    ErrorBanner(formError)
                }
                Spacer(Modifier.height(18.dp))
                FlowButton(
                    text = if (submitting) "Sending…" else "Send request",
                    loading = submitting,
                    onClick = {
                        formError = ""
                        val s = startDate
                        val e = endDate
                        if (selectedType.isBlank()) { formError = "Pick a leave type."; return@FlowButton }
                        if (s.isBlank() || e.isBlank()) { formError = "Pick both dates."; return@FlowButton }
                        if (e < s) { formError = "End date must be on or after the start date."; return@FlowButton }
                        submitting = true
                        vm.submitLeave(selectedType, s, e) { err ->
                            submitting = false
                            if (err != null) {
                                formError = err
                            } else {
                                sheetOpen = false
                                leaveType = ""
                                notice = "Leave request sent to your manager."
                            }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(
                    onClick = { if (!submitting) sheetOpen = false },
                    modifier = Modifier.fillMaxWidth(),
                ) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }

    if (dateTarget != 0) {
        val initial = if (dateTarget == 1) startDate else endDate
        val initialMillis = Formats.parseDate(initial)?.let { it.toUtcMillis() } ?: LocalDate.now().toUtcMillis()
        val pickerState = rememberDatePickerState(initialSelectedDateMillis = initialMillis)
        DatePickerDialog(
            onDismissRequest = { dateTarget = 0 },
            confirmButton = {
                TextButton(onClick = {
                    val picked = pickerState.selectedDateMillis?.toLocalDateUtc()
                    if (picked != null) {
                        val iso = picked.toString()
                        if (dateTarget == 1) {
                            startDate = iso
                            if (endDate < iso) endDate = iso
                        } else {
                            endDate = iso
                        }
                    }
                    dateTarget = 0
                }) { Text("Select") }
            },
            dismissButton = {
                TextButton(onClick = { dateTarget = 0 }) { Text("Cancel") }
            },
        ) {
            DatePicker(state = pickerState)
        }
    }
}

@Composable
private fun BalanceCard(b: LeaveBalance) {
    val total = b.entitled_hundredths + b.carryover_hundredths + b.adjustments_hundredths
    FlowCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Box(
                modifier = Modifier
                    .size(42.dp)
                    .clip(RoundedCornerShape(13.dp))
                    .background(MaterialTheme.colorScheme.primaryContainer),
                contentAlignment = Alignment.Center,
            ) {
                Icon(
                    Icons.Rounded.CalendarMonth,
                    contentDescription = null,
                    tint = MaterialTheme.colorScheme.onPrimaryContainer,
                    modifier = Modifier.size(20.dp),
                )
            }
            Spacer(Modifier.width(12.dp))
            Column(modifier = Modifier.weight(1f)) {
                Text(leaveKindLabel(b.kind), style = MaterialTheme.typography.titleSmall)
                Spacer(Modifier.height(2.dp))
                Text(
                    buildString {
                        append("Used ${Formats.leaveDays(b.used_hundredths)}")
                        if (b.pending_hundredths > 0) append(" · Pending ${Formats.leaveDays(b.pending_hundredths)}")
                        if (total > 0) append(" of ${Formats.leaveDays(total)}")
                    },
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Column(horizontalAlignment = Alignment.End) {
                Text(
                    Formats.leaveDays(b.available_hundredths),
                    style = MaterialTheme.typography.headlineMedium,
                    color = MaterialTheme.colorScheme.onSurface,
                )
                Text(
                    "days left",
                    style = MaterialTheme.typography.labelSmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

@Composable
private fun LeaveRow(l: LeaveRequest) {
    FlowCard {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(modifier = Modifier.weight(1f)) {
                Text(leaveKindLabel(l.kind), style = MaterialTheme.typography.titleSmall)
                Spacer(Modifier.height(2.dp))
                Text(
                    Formats.dateRange(l.start_date, l.end_date),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            StatusPill(statusLabel(l.status), statusTone(l.status))
        }
    }
}

@Composable
private fun DateField(modifier: Modifier = Modifier, label: String, value: String, onClick: () -> Unit) {
    Column(
        modifier = modifier
            .clip(MaterialTheme.shapes.medium)
            .background(MaterialTheme.colorScheme.surfaceContainer)
            .clickable(onClick = onClick)
            .padding(horizontal = 14.dp, vertical = 12.dp),
    ) {
        Text(label, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Spacer(Modifier.height(4.dp))
        Text(
            Formats.date(value),
            style = MaterialTheme.typography.titleSmall,
            fontWeight = FontWeight.SemiBold,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
    }
}

private fun LocalDate.toUtcMillis(): Long =
    this.atStartOfDay(ZoneOffset.UTC).toInstant().toEpochMilli()

private fun Long.toLocalDateUtc(): LocalDate =
    Instant.ofEpochMilli(this).atZone(ZoneOffset.UTC).toLocalDate()

private fun daysBetween(start: String, end: String): Long {
    val s = Formats.parseDate(start) ?: return 0
    val e = Formats.parseDate(end) ?: return 0
    return ChronoUnit.DAYS.between(s, e) + 1
}
