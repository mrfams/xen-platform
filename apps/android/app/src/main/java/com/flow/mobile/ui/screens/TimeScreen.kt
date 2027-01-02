package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.AccessTime
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.Punch
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.SectionHeader
import com.flow.mobile.ui.StatusPill
import com.flow.mobile.ui.main.MainUiState
import kotlinx.coroutines.delay

@Composable
fun TimeScreen(
    state: MainUiState,
    modifier: Modifier = Modifier,
    onRefresh: () -> Unit,
    onClockIn: () -> Unit,
    onClockOut: () -> Unit,
    onOpenTimesheet: (String) -> Unit,
    onDismissMessage: () -> Unit,
    onBack: (() -> Unit)? = null,
) {
    val nowMillis by produceState(initialValue = System.currentTimeMillis()) {
        while (true) {
            delay(15000)
            value = System.currentTimeMillis()
        }
    }
    val weekMinutes = state.punches.sumOf { p ->
        when {
            p.punch_out.isNotBlank() -> p.work_minutes
            Formats.parseInstant(p.punch_in)?.let { it.toEpochMilli() <= nowMillis } == true ->
                ((nowMillis - (Formats.parseInstant(p.punch_in)?.toEpochMilli() ?: nowMillis)) / 60000)
            else -> 0L
        }
    }
    val todayMinutes = todayPunches(state).sumOf { p ->
        when {
            p.punch_out.isNotBlank() -> p.work_minutes
            else -> ((nowMillis - (Formats.parseInstant(p.punch_in)?.toEpochMilli() ?: nowMillis)).coerceAtLeast(0) / 60000)
        }
    }

    LazyColumn(
        modifier = modifier.fillMaxSize().statusBarsPadding(),
        contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 10.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        item {
            Row(verticalAlignment = Alignment.CenterVertically) {
                if (onBack != null) {
                    IconButton(onClick = onBack) {
                        Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
                    }
                    Spacer(Modifier.width(4.dp))
                }
                Column(modifier = Modifier.weight(1f)) {
                    Text("Time", style = MaterialTheme.typography.headlineLarge)
                    Spacer(Modifier.height(2.dp))
                    Text(
                        "Clock in, your hours and timesheets.",
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                if (state.refreshing) {
                    CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                    Spacer(Modifier.width(6.dp))
                }
                IconButton(onClick = onRefresh, enabled = !state.refreshing) {
                    Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
        }

        if (state.error.isNotBlank()) {
            item { ErrorBanner(state.error, onRetry = onRefresh) }
        }

        item {
            ClockCard(state = state, onClockIn = onClockIn, onClockOut = onClockOut)
        }

        item {
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                StatTile(
                    modifier = Modifier.weight(1f),
                    label = "Today",
                    value = Formats.durationMinutes(todayMinutes),
                )
                StatTile(
                    modifier = Modifier.weight(1f),
                    label = "This week",
                    value = Formats.durationMinutes(weekMinutes),
                )
                StatTile(
                    modifier = Modifier.weight(1f),
                    label = "Punches",
                    value = todayPunches(state).size.toString(),
                )
            }
        }

        item { SectionHeader("Today's punches") }
        item {
            val list = todayPunches(state)
            if (list.isEmpty()) {
                FlowCard {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.AccessTime, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(20.dp))
                        Spacer(Modifier.width(10.dp))
                        Text(
                            "No punches yet today. Tap Clock in to start your shift.",
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            } else {
                FlowCard(contentPadding = PaddingValues(0.dp)) {
                    list.forEachIndexed { index, p ->
                        PunchRow(p, nowMillis)
                        if (index < list.size - 1) {
                            Box(
                                Modifier
                                    .fillMaxWidth()
                                    .padding(horizontal = 18.dp)
                                    .height(1.dp)
                                    .background(MaterialTheme.colorScheme.outlineVariant.copy(alpha = 0.6f)),
                            )
                        }
                    }
                }
            }
        }

        item { SectionHeader("Timesheets") }
        item {
            if (state.timesheets.isEmpty()) {
                FlowCard {
                    Column(modifier = Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                        Text("No timesheets yet", style = MaterialTheme.typography.titleSmall)
                        Spacer(Modifier.height(4.dp))
                        Text(
                            "Your manager builds a timesheet from your hours. It will show here when ready.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            textAlign = androidx.compose.ui.text.style.TextAlign.Center,
                        )
                    }
                }
            } else {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    state.timesheets.forEach { ts ->
                        FlowCard(onClick = { onOpenTimesheet(ts.id) }) {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Box(
                                    modifier = Modifier
                                        .size(40.dp)
                                        .clip(RoundedCornerShape(12.dp))
                                        .background(MaterialTheme.colorScheme.primaryContainer),
                                    contentAlignment = Alignment.Center,
                                ) {
                                    Text(
                                        Formats.shortDate(ts.period_start).substringBefore(" "),
                                        style = MaterialTheme.typography.titleMedium,
                                        color = MaterialTheme.colorScheme.onPrimaryContainer,
                                    )
                                }
                                Spacer(Modifier.width(12.dp))
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(
                                        Formats.dateRange(ts.period_start, ts.period_end),
                                        style = MaterialTheme.typography.titleSmall,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                    )
                                    Spacer(Modifier.height(2.dp))
                                    Text(
                                        "Regular ${Formats.hours(ts.regular_hundredths)}" +
                                            (if (ts.overtime_hundredths > 0) " · Overtime ${Formats.hours(ts.overtime_hundredths)}" else ""),
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    )
                                }
                                StatusPill(statusLabel(ts.status), statusTone(ts.status))
                                Spacer(Modifier.width(4.dp))
                                Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(18.dp))
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun StatTile(modifier: Modifier = Modifier, label: String, value: String) {
    FlowCard(modifier = modifier, contentPadding = PaddingValues(horizontal = 14.dp, vertical = 14.dp)) {
        Text(label, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, maxLines = 1)
        Spacer(Modifier.height(6.dp))
        Text(value, style = MaterialTheme.typography.titleLarge, color = MaterialTheme.colorScheme.onSurface, maxLines = 1)
    }
}

@Composable
private fun PunchRow(p: Punch, nowMillis: Long) {
    val open = p.punch_out.isBlank()
    Row(
        modifier = Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 13.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    Formats.timeOf(p.punch_in),
                    style = MaterialTheme.typography.titleSmall,
                    fontWeight = FontWeight.SemiBold,
                )
                Text(
                    "  →  ",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Text(
                    if (open) "now" else Formats.timeOf(p.punch_out),
                    style = MaterialTheme.typography.titleSmall,
                    color = if (open) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurface,
                )
            }
            if (p.late_minutes > 0) {
                Spacer(Modifier.height(2.dp))
                Text("Late by ${Formats.durationMinutes(p.late_minutes)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        if (open) {
            StatusPill("In progress", com.flow.mobile.ui.PillTone.Accent)
        } else {
            Text(
                Formats.durationMinutes(p.work_minutes),
                style = MaterialTheme.typography.labelLarge,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
    }
}
