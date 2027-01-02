package com.flow.mobile.ui.screens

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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Payments
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.flow.mobile.ui.DividerLine
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.KeyValueRow
import com.flow.mobile.ui.SectionHeader
import com.flow.mobile.ui.StatusPill
import com.flow.mobile.ui.main.MainUiState
import com.flow.mobile.ui.netFromPayslip

@Composable
fun PayScreen(
    state: MainUiState,
    modifier: Modifier = Modifier,
    onRefresh: () -> Unit,
    onOpenPayslip: (String) -> Unit,
    onBack: (() -> Unit)? = null,
) {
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
                    Text("Pay", style = MaterialTheme.typography.headlineLarge)
                    Spacer(Modifier.height(2.dp))
                    Text(
                        "Payslips and your pay details.",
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

        if (state.selfLoaded && state.employee?.id.isNullOrBlank()) {
            item {
                FlowCard {
                    Text("Your login is not linked to a staff record yet", style = MaterialTheme.typography.titleSmall)
                    Spacer(Modifier.height(4.dp))
                    Text(
                        "Ask your HR admin to link your login to your employee record. Payslips and pay details will then show here.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }

        if (state.loading) {
            item { CircularProgressIndicator(modifier = Modifier.padding(top = 30.dp).size(26.dp), strokeWidth = 2.5.dp) }
        }

        val latest = state.payslips.firstOrNull()
        if (latest != null) {
            item {
                val net = netFromPayslip(latest.body)
                FlowCard(
                    containerColor = MaterialTheme.colorScheme.primary,
                    onClick = { onOpenPayslip(latest.id) },
                ) {
                    Text(
                        "LATEST PAYSLIP",
                        style = MaterialTheme.typography.labelSmall,
                        color = MaterialTheme.colorScheme.onPrimary.copy(alpha = 0.75f),
                    )
                    Spacer(Modifier.height(10.dp))
                    Text(
                        if (net != null) Formats.money(net, state.currency) else latest.label.ifBlank { "Payslip" },
                        style = MaterialTheme.typography.displaySmall,
                        color = MaterialTheme.colorScheme.onPrimary,
                    )
                    Spacer(Modifier.height(4.dp))
                    Text(
                        "${latest.label.ifBlank { "Payslip" }} · ${Formats.dateRange(latest.period_start, latest.period_end)}",
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onPrimary.copy(alpha = 0.85f),
                    )
                    Spacer(Modifier.height(14.dp))
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(
                            "Paid ${Formats.date(latest.pay_date)}",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onPrimary.copy(alpha = 0.85f),
                            modifier = Modifier.weight(1f),
                        )
                        Text(
                            "Open payslip",
                            style = MaterialTheme.typography.labelLarge,
                            color = MaterialTheme.colorScheme.onPrimary,
                        )
                        Icon(
                            Icons.AutoMirrored.Rounded.KeyboardArrowRight,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.onPrimary,
                            modifier = Modifier.size(18.dp),
                        )
                    }
                }
            }
        }

        if (state.selfLoaded && !state.employee?.id.isNullOrBlank()) {
            item { SectionHeader(if (latest != null) "All payslips" else "Payslips") }
            if (state.payslips.isEmpty() && !state.loading) {
                item {
                    EmptyState(
                        icon = Icons.Rounded.Payments,
                        title = "No payslips yet",
                        body = "Payslips appear here after your employer runs payroll and writes your payslip.",
                    )
                }
            } else {
                items(state.payslips.size) { i ->
                    val p = state.payslips[i]
                    val net = netFromPayslip(p.body)
                    FlowCard(onClick = { onOpenPayslip(p.id) }) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Box(
                                modifier = Modifier
                                    .size(44.dp)
                                    .clip(RoundedCornerShape(13.dp))
                                    .background(MaterialTheme.colorScheme.primaryContainer),
                                contentAlignment = Alignment.Center,
                            ) {
                                Text(
                                    Formats.shortDate(p.pay_date).substringBefore(" "),
                                    style = MaterialTheme.typography.titleMedium,
                                    color = MaterialTheme.colorScheme.onPrimaryContainer,
                                    fontWeight = FontWeight.SemiBold,
                                )
                            }
                            Spacer(Modifier.width(12.dp))
                            Column(modifier = Modifier.weight(1f)) {
                                Text(
                                    p.label.ifBlank { "Payslip" },
                                    style = MaterialTheme.typography.titleSmall,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                                Spacer(Modifier.height(2.dp))
                                Text(
                                    Formats.dateRange(p.period_start, p.period_end),
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                            }
                            Column(horizontalAlignment = Alignment.End) {
                                if (net != null) {
                                    Text(
                                        Formats.money(net, state.currency),
                                        style = MaterialTheme.typography.titleSmall,
                                        color = MaterialTheme.colorScheme.onSurface,
                                    )
                                    Spacer(Modifier.height(4.dp))
                                }
                                StatusPill(statusLabel(p.status), statusTone(p.status))
                            }
                        }
                    }
                }
            }
        }

        val emp = state.employee
        if (emp != null && !emp.id.isNullOrBlank()) {
            item { SectionHeader("Pay details") }
            item {
                val term = emp.terms.lastOrNull { it.effective_to.isBlank() } ?: emp.terms.lastOrNull()
                FlowCard {
                    KeyValueRow("Status", statusLabel(emp.status))
                    DividerLine()
                    KeyValueRow("Start date", Formats.date(emp.start_date))
                    if (!term?.kind.isNullOrBlank() || (term?.amount_cents ?: 0) > 0) {
                        DividerLine()
                        KeyValueRow(
                            "Pay",
                            "${Formats.money(term?.amount_cents ?: 0, state.currency)} per ${term?.pay_frequency.orEmpty().ifBlank { "period" }}" +
                                if (!term?.kind.isNullOrBlank()) " (${statusLabel(term?.kind.orEmpty())})" else "",
                        )
                    }
                    DividerLine()
                    KeyValueRow("Bank", if (emp.bank_last4.isNotBlank()) "•••• ${emp.bank_last4}" else "No bank details on file")
                    if (!emp.employee_number.isNullOrBlank()) {
                        DividerLine()
                        KeyValueRow("Employee number", emp.employee_number)
                    }
                }
            }
        }
    }
}
