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
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Chat
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.CalendarMonth
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material.icons.rounded.Notifications
import androidx.compose.material.icons.rounded.Payments
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Sync
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.SectionHeader
import com.flow.mobile.ui.StatusPill
import com.flow.mobile.ui.main.MainUiState
import com.flow.mobile.ui.main.WaitingItem
import com.flow.mobile.ui.main.WaitingKind

@Composable
fun TodayScreen(
    state: MainUiState,
    modifier: Modifier = Modifier,
    onRefresh: () -> Unit,
    onOpenChat: () -> Unit,
    onClockIn: () -> Unit,
    onClockOut: () -> Unit,
    onSeeWaiting: () -> Unit,
    onOpenLeave: () -> Unit,
    onSeePay: () -> Unit,
    onDismissMessage: () -> Unit,
) {
    val firstName = state.me?.name?.trim()?.substringBefore(" ")
        ?: state.employee?.first_name?.takeIf { it.isNotBlank() }
    val greeting = if (firstName.isNullOrBlank()) Formats.greeting() else "${Formats.greeting()}, $firstName"

    LazyColumn(
        modifier = modifier.fillMaxSize().statusBarsPadding(),
        contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 10.dp, bottom = 28.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        item {
            Row(verticalAlignment = Alignment.Top) {
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        Formats.longDateNow().uppercase(),
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        letterSpacing = 1.1.sp,
                    )
                    Spacer(Modifier.height(6.dp))
                    Text(
                        greeting,
                        style = MaterialTheme.typography.headlineLarge,
                        color = MaterialTheme.colorScheme.onBackground,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                    if (state.orgName.isNotBlank()) {
                        Spacer(Modifier.height(2.dp))
                        Text(
                            state.orgName,
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    if (state.refreshing) {
                        CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                        Spacer(Modifier.width(6.dp))
                    }
                    IconButton(onClick = onRefresh, enabled = !state.refreshing) {
                        Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    Spacer(Modifier.width(2.dp))
                    Box(
                        modifier = Modifier
                            .size(44.dp)
                            .clip(CircleShape)
                            .background(MaterialTheme.colorScheme.primary)
                            .clickable(onClick = onOpenChat),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(Icons.AutoMirrored.Rounded.Chat, contentDescription = "Ask Flow", tint = MaterialTheme.colorScheme.onPrimary, modifier = Modifier.size(21.dp))
                    }
                }
            }
        }

        if (state.error.isNotBlank()) {
            item { ErrorBanner(state.error, onRetry = onRefresh) }
        }

        if (state.loading) {
            item { ErrorBanner("Loading your workspace…") }
        }

        item {
            ClockCard(
                state = state,
                onClockIn = onClockIn,
                onClockOut = onClockOut,
            )
        }

        if (state.queue.count > 0) {
            item {
                FlowCard(
                    containerColor = MaterialTheme.colorScheme.surfaceContainer,
                    onClick = onRefresh,
                ) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.Sync, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(20.dp))
                        Spacer(Modifier.width(10.dp))
                        Column(modifier = Modifier.weight(1f)) {
                            Text("Waiting to sync", style = MaterialTheme.typography.titleSmall)
                            Text(
                                "${state.queue.count} punch${if (state.queue.count == 1) "" else "es"} saved on this phone. It sends when you are online.",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }

        // Waiting for you
        item {
            SectionHeader(
                title = "Waiting for you",
                actionLabel = if (state.waiting.isNotEmpty()) "See all" else null,
                onAction = onSeeWaiting,
            )
        }
        item {
            if (state.waiting.isEmpty()) {
                FlowCard {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.CheckCircle, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(24.dp))
                        Spacer(Modifier.width(12.dp))
                        Column {
                            Text("All clear", style = MaterialTheme.typography.titleSmall)
                            Spacer(Modifier.height(2.dp))
                            Text(
                                "Nothing waits for your decision right now. Flow will show bills, approvals and alerts here.",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }
            } else {
                FlowCard(contentPadding = PaddingValues(0.dp)) {
                    state.waiting.take(3).forEachIndexed { index, item ->
                        WaitingRow(item = item, onClick = onSeeWaiting)
                        if (index < minOf(2, state.waiting.size - 1)) {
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

        // Leave
        item {
            SectionHeader(title = "Leave", actionLabel = "Open leave", onAction = onOpenLeave)
        }
        item {
            if (state.balances.isEmpty()) {
                FlowCard(onClick = onOpenLeave) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Icon(Icons.Rounded.CalendarMonth, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(22.dp))
                        Spacer(Modifier.width(12.dp))
                        Column(modifier = Modifier.weight(1f)) {
                            Text("Leave and time off", style = MaterialTheme.typography.titleSmall)
                            Text(
                                "Check balances and request days off.",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            } else {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .horizontalScroll(rememberScrollState()),
                    horizontalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    state.balances.forEach { b ->
                        FlowCard(
                            modifier = Modifier.width(150.dp),
                            containerColor = MaterialTheme.colorScheme.surface,
                            onClick = onOpenLeave,
                        ) {
                            Text(
                                leaveKindLabel(b.kind),
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                            Spacer(Modifier.height(8.dp))
                            Row(verticalAlignment = Alignment.Bottom) {
                                Text(
                                    Formats.leaveDays(b.available_hundredths),
                                    style = MaterialTheme.typography.headlineMedium,
                                    color = MaterialTheme.colorScheme.onSurface,
                                )
                                Spacer(Modifier.width(4.dp))
                                Text(
                                    "days left",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    modifier = Modifier.padding(bottom = 4.dp),
                                )
                            }
                        }
                    }
                }
            }
        }

        // Pay shortcut
        item {
            SectionHeader(title = "Pay", actionLabel = "Payslips", onAction = onSeePay)
        }
        item {
            val latest = state.payslips.firstOrNull()
            FlowCard(onClick = onSeePay) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Box(
                        modifier = Modifier
                            .size(42.dp)
                            .clip(RoundedCornerShape(13.dp))
                            .background(MaterialTheme.colorScheme.primaryContainer),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(Icons.Rounded.Payments, contentDescription = null, tint = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.size(21.dp))
                    }
                    Spacer(Modifier.width(12.dp))
                    Column(modifier = Modifier.weight(1f)) {
                        if (latest != null) {
                            val net = com.flow.mobile.ui.netFromPayslip(latest.body)
                            Text(
                                latest.label.ifBlank { "Latest payslip" },
                                style = MaterialTheme.typography.titleSmall,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                            Text(
                                buildString {
                                    append(Formats.dateRange(latest.period_start, latest.period_end))
                                    if (net != null) append(" · Net ${Formats.money(net, state.currency)}")
                                },
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                        } else {
                            Text("Payslips", style = MaterialTheme.typography.titleSmall)
                            Text(
                                "Your payslips will appear here after your next pay run.",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                    Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
        }

        if (state.fromCache && state.error.isNotBlank()) {
            item {
                Text(
                    "Showing saved data from this phone.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }
    }
}

@Composable
fun WaitingRow(item: WaitingItem, onClick: () -> Unit, trailing: @Composable (() -> Unit)? = null) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(horizontal = 18.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        val icon = when (item.kind) {
            WaitingKind.BILL, WaitingKind.BILL_POST -> Icons.Rounded.Payments
            WaitingKind.ALERT -> Icons.Rounded.ErrorOutline
            else -> Icons.Rounded.Notifications
        }
        val tint = when (item.kind) {
            WaitingKind.ALERT -> Color(0xFFB45309)
            else -> MaterialTheme.colorScheme.primary
        }
        Box(
            modifier = Modifier
                .size(38.dp)
                .clip(RoundedCornerShape(12.dp))
                .background(tint.copy(alpha = 0.12f)),
            contentAlignment = Alignment.Center,
        ) {
            Icon(icon, contentDescription = null, tint = tint, modifier = Modifier.size(19.dp))
        }
        Spacer(Modifier.width(12.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(
                item.title,
                style = MaterialTheme.typography.titleSmall,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(2.dp))
            Text(
                item.desc,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
            Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(top = 6.dp)) {
                StatusPill(
                    when (item.kind) {
                        WaitingKind.BILL -> "Bill to approve"
                        WaitingKind.BILL_POST -> "Ready to post"
                        WaitingKind.ALERT -> "Alert"
                        WaitingKind.LEAVE -> "Leave request"
                        WaitingKind.AGENT_APPROVAL -> "Agent approval"
                    },
                    if (item.kind == WaitingKind.ALERT) PillTone.Warn else PillTone.Accent,
                )
                if (item.whenRaw.isNotBlank()) {
                    Spacer(Modifier.width(8.dp))
                    Text(
                        Formats.relative(item.whenRaw),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        fontWeight = FontWeight.Normal,
                    )
                }
            }
        }
        if (trailing != null) trailing()
        else Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(20.dp))
    }
}
