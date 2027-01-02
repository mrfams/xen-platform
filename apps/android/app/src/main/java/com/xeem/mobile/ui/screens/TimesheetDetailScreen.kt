package com.xeem.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.Timesheet
import com.xeem.mobile.ui.DividerLine
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemButton
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.KeyValueRow
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.SectionHeader
import com.xeem.mobile.ui.StatusPill
import kotlinx.coroutines.launch

@Composable
fun TimesheetDetailScreen(app: AppContainer, timesheetId: String, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    val me = remember { app.session.cachedMe() }
    val isManager = (me?.role_rank ?: 0) >= 3 || me?.role in setOf("owner", "admin", "manager")

    var sheet by remember { mutableStateOf<Timesheet?>(null) }
    var loading by remember { mutableStateOf(true) }
    var error by remember { mutableStateOf("") }
    var submitting by remember { mutableStateOf(false) }
    var notice by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            loading = true
            error = ""
            try {
                sheet = repo.timesheet(timesheetId)
            } catch (e: ApiException) {
                error = e.message
            } finally { loading = false }
        }
    }

    LaunchedEffect(timesheetId) { load() }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .statusBarsPadding(),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Text("Timesheet", style = MaterialTheme.typography.titleLarge, modifier = Modifier.weight(1f))
            if (sheet != null) {
                StatusPill(statusLabel(sheet!!.status), statusTone(sheet!!.status))
            }
        }

        when {
            loading -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(modifier = Modifier.size(28.dp), strokeWidth = 2.5.dp)
            }
            sheet == null -> Column(Modifier.padding(20.dp)) {
                if (error.isNotBlank()) ErrorBanner(error, onRetry = { load() })
            }
            else -> {
                val ts = sheet!!
                LazyColumn(
                    modifier = Modifier.fillMaxSize(),
                    contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 30.dp),
                    verticalArrangement = Arrangement.spacedBy(14.dp),
                ) {
                    if (error.isNotBlank()) item { ErrorBanner(error, onRetry = { load() }) }
                    if (notice.isNotBlank()) {
                        item {
                            XeemCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Text(notice, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                                    androidx.compose.material3.TextButton(onClick = { notice = "" }) { Text("OK") }
                                }
                            }
                        }
                    }
                    item {
                        XeemCard {
                            Text(
                                Formats.dateRange(ts.period_start, ts.period_end),
                                style = MaterialTheme.typography.headlineMedium,
                            )
                            if (!ts.employee_name.isNullOrBlank()) {
                                Spacer(Modifier.height(2.dp))
                                Text(
                                    ts.employee_name,
                                    style = MaterialTheme.typography.bodyMedium,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                            }
                            Spacer(Modifier.height(14.dp))
                            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                MiniStat(Modifier.weight(1f), "Regular", Formats.hours(ts.regular_hundredths))
                                MiniStat(Modifier.weight(1f), "Overtime", Formats.hours(ts.overtime_hundredths))
                                MiniStat(Modifier.weight(1f), "Other", Formats.hours(ts.other_hundredths))
                            }
                            Spacer(Modifier.height(12.dp))
                            DividerLine()
                            KeyValueRow("Worked", Formats.durationMinutes(ts.worked_minutes.toLong()))
                            if (ts.absence_days > 0) {
                                DividerLine()
                                KeyValueRow("Absence days", ts.absence_days.toString())
                            }
                            if (ts.rejected_reason.isNotBlank()) {
                                DividerLine()
                                KeyValueRow("Rejected reason", ts.rejected_reason)
                            }
                        }
                    }

                    if (isManager && (ts.status == "draft" || ts.status == "rejected")) {
                        item {
                            Column {
                                XeemButton(
                                    text = if (submitting) "Submitting…" else "Submit for approval",
                                    loading = submitting,
                                    onClick = {
                                        submitting = true
                                        notice = ""
                                        error = ""
                                        scope.launch {
                                            try {
                                                repo.submitTimesheet(ts.id)
                                                sheet = repo.timesheet(ts.id)
                                                notice = "Timesheet submitted. A manager can approve it now."
                                            } catch (e: ApiException) {
                                                error = e.message
                                            } finally { submitting = false }
                                        }
                                    },
                                )
                                Spacer(Modifier.height(6.dp))
                                Text(
                                    "After submit, a manager (not the same person) approves it. Approved hours go to payroll.",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                            }
                        }
                    }

                    item { SectionHeader("Lines") }
                    if (ts.lines.isEmpty()) {
                        item {
                            XeemCard {
                                Text(
                                    "No lines on this timesheet yet.",
                                    style = MaterialTheme.typography.bodyMedium,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                            }
                        }
                    } else {
                        items(ts.lines.size) { i ->
                            val l = ts.lines[i]
                            XeemCard(contentPadding = PaddingValues(horizontal = 16.dp, vertical = 12.dp)) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text(
                                            Formats.dayLabel(l.work_date),
                                            style = MaterialTheme.typography.titleSmall,
                                        )
                                        Spacer(Modifier.height(2.dp))
                                        Text(
                                            listOf(
                                                statusLabel(l.kind),
                                                l.source.takeIf { it.isNotBlank() }?.let { Formats.titleCase(it) }.orEmpty(),
                                                l.note.takeIf { it.isNotBlank() }.orEmpty(),
                                            ).filter { it.isNotBlank() }.joinToString(" · "),
                                            style = MaterialTheme.typography.bodySmall,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                                        )
                                    }
                                    Text(
                                        Formats.hours(l.hours_hundredths),
                                        style = MaterialTheme.typography.titleSmall,
                                        color = MaterialTheme.colorScheme.onSurface,
                                    )
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun MiniStat(modifier: Modifier = Modifier, label: String, value: String) {
    Column(
        modifier = modifier
            .background(MaterialTheme.colorScheme.surfaceContainer, MaterialTheme.shapes.medium)
            .padding(horizontal = 10.dp, vertical = 10.dp),
    ) {
        Text(label, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Spacer(Modifier.height(4.dp))
        Text(value, style = MaterialTheme.typography.titleSmall, maxLines = 1)
    }
}
