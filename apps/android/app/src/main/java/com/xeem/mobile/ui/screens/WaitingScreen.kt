package com.xeem.mobile.ui.screens

import androidx.compose.foundation.background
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
import androidx.compose.foundation.rememberScrollState as rememberScroll
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.ui.PrettyJson
import com.xeem.mobile.ui.DividerLine
import com.xeem.mobile.ui.EmptyState
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemButton
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemSecondaryButton
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.KeyValueRow
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.SkeletonList
import com.xeem.mobile.ui.StatusPill
import com.xeem.mobile.ui.main.MainUiState
import com.xeem.mobile.ui.main.MainViewModel
import com.xeem.mobile.ui.main.WaitingItem
import com.xeem.mobile.ui.main.WaitingKind
import kotlinx.coroutines.launch
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun WaitingScreen(
    app: AppContainer,
    vm: MainViewModel,
    state: MainUiState,
    modifier: Modifier = Modifier,
    onOpenChat: (String?) -> Unit,
) {
    val scope = rememberCoroutineScope()
    var filter by remember { mutableStateOf("all") }
    var selected by remember { mutableStateOf<WaitingItem?>(null) }
    var actionBusy by remember { mutableStateOf("") }
    var sheetError by remember { mutableStateOf("") }
    val sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)

    val pendingCount = state.waiting.count { it.kind == WaitingKind.AGENT_APPROVAL || it.kind == WaitingKind.LEAVE }
    val billCount = state.waiting.count { it.kind == WaitingKind.BILL || it.kind == WaitingKind.BILL_POST }
    val alertCount = state.waiting.count { it.kind == WaitingKind.ALERT }
    val filtered = when (filter) {
        "approvals" -> state.waiting.filter { it.kind == WaitingKind.AGENT_APPROVAL || it.kind == WaitingKind.LEAVE }
        "bills" -> state.waiting.filter { it.kind == WaitingKind.BILL || it.kind == WaitingKind.BILL_POST }
        "alerts" -> state.waiting.filter { it.kind == WaitingKind.ALERT }
        else -> state.waiting
    }

    Column(
        modifier = modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .statusBarsPadding(),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 20.dp, end = 14.dp, top = 10.dp, bottom = 2.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text("Waiting", style = MaterialTheme.typography.headlineLarge)
                Spacer(Modifier.height(2.dp))
                Text(
                    "Things that need your decision.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (state.refreshing) {
                CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                Spacer(Modifier.width(6.dp))
            }
            IconButton(onClick = { vm.refresh() }, enabled = !state.refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }

        if (state.waiting.isNotEmpty()) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState())
                    .padding(horizontal = 20.dp, vertical = 8.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                FilterPill("All", state.waiting.size, filter == "all") { filter = "all" }
                if (pendingCount > 0) FilterPill("Approvals", pendingCount, filter == "approvals") { filter = "approvals" }
                if (billCount > 0) FilterPill("Bills", billCount, filter == "bills") { filter = "bills" }
                if (alertCount > 0) FilterPill("Alerts", alertCount, filter == "alerts") { filter = "alerts" }
            }
        }

        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            if (state.error.isNotBlank()) item { ErrorBanner(state.error, onRetry = { vm.refresh() }) }

            if (state.loading && !state.waitingLoaded) {
                item { SkeletonList(3) }
            } else if (state.waiting.isEmpty()) {
                item {
                    XeemCard {
                        EmptyState(
                            icon = Icons.Rounded.CheckCircle,
                            title = "All clear",
                            body = "Nothing waits for your decision right now. When Xeem prepares a bill, gets a leave request, finds an alert or needs your OK for a change, it will show here.",
                        )
                    }
                }
            } else if (filtered.isEmpty()) {
                item {
                    XeemCard {
                        Text(
                            "Nothing in this filter.",
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            } else {
                items(filtered.size) { i ->
                    val item = filtered[i]
                    XeemCard(contentPadding = PaddingValues(0.dp), onClick = {
                        sheetError = ""
                        selected = item
                        scope.launch { sheetState.show() }
                    }) {
                        WaitingRow(item = item, onClick = {
                            sheetError = ""
                            selected = item
                            scope.launch { sheetState.show() }
                        })
                    }
                }
            }
        }
    }

    val item = selected
    if (item != null) {
        ModalBottomSheet(
            onDismissRequest = { if (actionBusy.isBlank()) selected = null },
            sheetState = sheetState,
            containerColor = MaterialTheme.colorScheme.surface,
            dragHandle = null,
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .navigationBarsPadding()
                    .verticalScroll(rememberScroll())
                    .padding(horizontal = 20.dp, vertical = 18.dp),
            ) {
                Row(verticalAlignment = Alignment.CenterVertically) {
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
                    Spacer(Modifier.weight(1f))
                    if (item.whenRaw.isNotBlank()) {
                        Text(
                            Formats.relative(item.whenRaw),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
                Spacer(Modifier.height(12.dp))
                Text(item.title, style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(6.dp))
                Text(
                    item.desc,
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(16.dp))

                when (item.kind) {
                    WaitingKind.BILL, WaitingKind.BILL_POST -> {
                        val b = item.bill
                        XeemCard {
                            KeyValueRow("Vendor", b?.counterparty.orEmpty().ifBlank { "—" })
                            DividerLine()
                            KeyValueRow("Bill number", b?.number.orEmpty().ifBlank { "—" })
                            DividerLine()
                            KeyValueRow("Status", statusLabel(b?.status.orEmpty()))
                            if (!b?.issue_date.isNullOrBlank()) {
                                DividerLine()
                                KeyValueRow("Issue date", Formats.date(b?.issue_date))
                            }
                            if (!b?.due_date.isNullOrBlank()) {
                                DividerLine()
                                KeyValueRow("Due date", Formats.date(b?.due_date))
                            }
                            DividerLine()
                            KeyValueRow("Subtotal", Formats.money(b?.subtotal_cents ?: 0, b?.currency?.ifBlank { state.currency }))
                            if ((b?.tax_cents ?: 0) != 0L) {
                                DividerLine()
                                KeyValueRow("Tax", Formats.money(b?.tax_cents ?: 0, b?.currency?.ifBlank { state.currency }))
                            }
                            DividerLine()
                            KeyValueRow("Total", Formats.money(b?.total_cents ?: 0, b?.currency?.ifBlank { state.currency }), emphasize = true)
                        }
                        Spacer(Modifier.height(16.dp))
                        if (item.kind == WaitingKind.BILL) {
                            XeemButton(
                                text = if (actionBusy == "act") "Approving…" else "Approve bill",
                                loading = actionBusy == "act",
                                onClick = {
                                    actionBusy = "act"
                                    sheetError = ""
                                    vm.approveBill(item.id) { err ->
                                        actionBusy = ""
                                        if (err == null) selected = null else sheetError = err
                                    }
                                },
                            )
                            Spacer(Modifier.height(6.dp))
                            Text(
                                "Approving records your decision. Posting to the ledger is the next step.",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        } else {
                            XeemButton(
                                text = if (actionBusy == "act") "Posting…" else "Post to ledger",
                                loading = actionBusy == "act",
                                onClick = {
                                    actionBusy = "act"
                                    sheetError = ""
                                    vm.postBill(item.id) { err ->
                                        actionBusy = ""
                                        if (err == null) selected = null else sheetError = err
                                    }
                                },
                            )
                            Spacer(Modifier.height(6.dp))
                            Text(
                                "This writes the journal entry for the bill. It appears in reports and the trial balance.",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                    WaitingKind.ALERT -> {
                        XeemCard {
                            KeyValueRow("Type", Formats.titleCase(item.title))
                            DividerLine()
                            KeyValueRow("Reference", item.id.take(8))
                        }
                        Spacer(Modifier.height(16.dp))
                        XeemButton(
                            text = if (actionBusy == "act") "Saving…" else "Acknowledge",
                            loading = actionBusy == "act",
                            onClick = {
                                actionBusy = "act"
                                sheetError = ""
                                vm.ackAlert(item.id) { err ->
                                    actionBusy = ""
                                    if (err == null) selected = null else sheetError = err
                                }
                            },
                        )
                    }
                    WaitingKind.LEAVE -> {
                        val leave = item.leave
                        XeemCard {
                            KeyValueRow("Employee", item.employeeName.ifBlank { "Team member" })
                            DividerLine()
                            KeyValueRow("Type", leaveKindLabel(leave?.kind.orEmpty()))
                            DividerLine()
                            KeyValueRow("Dates", Formats.dateRange(leave?.start_date, leave?.end_date))
                            DividerLine()
                            KeyValueRow("Status", statusLabel(leave?.status.orEmpty()))
                        }
                        Spacer(Modifier.height(16.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                            XeemSecondaryButton(
                                text = "Reject",
                                onClick = {
                                    actionBusy = "act"
                                    sheetError = ""
                                    vm.decideLeave(item.id, false) { err ->
                                        actionBusy = ""
                                        if (err == null) selected = null else sheetError = err
                                    }
                                },
                                loading = actionBusy == "act",
                                enabled = actionBusy.isBlank(),
                                modifier = Modifier.weight(1f),
                            )
                            XeemButton(
                                text = if (actionBusy == "act") "Saving…" else "Approve",
                                onClick = {
                                    actionBusy = "act"
                                    sheetError = ""
                                    vm.decideLeave(item.id, true) { err ->
                                        actionBusy = ""
                                        if (err == null) selected = null else sheetError = err
                                    }
                                },
                                loading = actionBusy == "act",
                                modifier = Modifier.weight(1f),
                            )
                        }
                    }
                    WaitingKind.AGENT_APPROVAL -> {
                        val p = item.pending
                        XeemCard {
                            p?.name?.takeIf { it.isNotBlank() }?.let {
                                KeyValueRow("Action", Formats.titleCase(it))
                                DividerLine()
                            }
                            Text(
                                "What Xeem will do",
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                            Spacer(Modifier.height(4.dp))
                            Text(
                                p?.description?.ifBlank { "Xeem wants to change something and needs your OK." }
                                    ?: "Xeem wants to change something and needs your OK.",
                                style = MaterialTheme.typography.bodyMedium,
                            )
                            val args: JsonObject? = p?.args
                            if (args != null && args.isNotEmpty()) {
                                Spacer(Modifier.height(10.dp))
                                Box(
                                    modifier = Modifier
                                        .fillMaxWidth()
                                        .background(MaterialTheme.colorScheme.surfaceContainer, RoundedCornerShape(12.dp))
                                        .padding(12.dp),
                                ) {
                                    Text(
                                        PrettyJson.encodeToString(JsonElement.serializer(), args),
                                        style = MaterialTheme.typography.bodySmall.copy(fontFamily = androidx.compose.ui.text.font.FontFamily.Monospace, fontSize = 11.5.sp),
                                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                                    )
                                }
                            }
                        }
                        Spacer(Modifier.height(16.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                            XeemSecondaryButton(
                                text = "Reject",
                                onClick = {
                                    actionBusy = "act"
                                    sheetError = ""
                                    vm.decideAgentPending(item.chatId, false) { err ->
                                        actionBusy = ""
                                        if (err == null) selected = null else sheetError = err
                                    }
                                },
                                loading = actionBusy == "act",
                                enabled = actionBusy.isBlank(),
                                modifier = Modifier.weight(1f),
                            )
                            XeemButton(
                                text = if (actionBusy == "act") "Running…" else "Approve",
                                onClick = {
                                    actionBusy = "act"
                                    sheetError = ""
                                    vm.decideAgentPending(item.chatId, true) { err ->
                                        actionBusy = ""
                                        if (err == null) selected = null else sheetError = err
                                    }
                                },
                                loading = actionBusy == "act",
                                modifier = Modifier.weight(1f),
                            )
                        }
                        Spacer(Modifier.height(8.dp))
                        Text(
                            "Approving runs the action inside Xeem policy. You can open the chat to see the result.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        TextButton(
                            onClick = {
                                selected = null
                                onOpenChat(item.chatId.ifBlank { null })
                            },
                            modifier = Modifier.fillMaxWidth(),
                            enabled = actionBusy.isBlank(),
                        ) { Text("Open in chat") }
                    }
                }

                if (sheetError.isNotBlank()) {
                    Spacer(Modifier.height(12.dp))
                    ErrorBanner(sheetError)
                }
                Spacer(Modifier.height(10.dp))
                TextButton(
                    onClick = { if (actionBusy.isBlank()) selected = null },
                    modifier = Modifier.fillMaxWidth(),
                    enabled = actionBusy.isBlank(),
                ) { Text("Close") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }
}

@Composable
private fun FilterPill(label: String, count: Int, selected: Boolean, onClick: () -> Unit) {
    FilterChip(
        selected = selected,
        onClick = onClick,
        label = { Text("$label · $count", fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal) },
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
