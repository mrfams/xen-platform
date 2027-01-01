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
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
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
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.Invoice
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.FlowTextField
import com.flow.mobile.ui.KeyValueRow
import com.flow.mobile.ui.DividerLine
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.StatusPill
import kotlinx.coroutines.launch

private val invoiceStatuses = listOf("" to "All", "open" to "Open", "paid" to "Paid", "void" to "Void", "draft" to "Draft")

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun InvoicesScreen(app: AppContainer, onBack: () -> Unit, onNew: () -> Unit = {}) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var items by remember { mutableStateOf<List<Invoice>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var statusFilter by rememberSaveable { mutableStateOf("") }
    var selected by remember { mutableStateOf<Invoice?>(null) }

    var paySheet by remember { mutableStateOf<Invoice?>(null) }
    var payAmount by remember { mutableStateOf("") }
    var payDate by remember { mutableStateOf(java.time.LocalDate.now().toString()) }
    var payMethod by remember { mutableStateOf("bank") }
    var payBusy by remember { mutableStateOf(false) }
    var payError by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try { items = repo.invoices(statusFilter) } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
        }
    }
    LaunchedEffect(statusFilter) { load() }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("Invoices", style = MaterialTheme.typography.headlineLarge)
                Text("Accounts receivable", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = onNew) {
                Icon(Icons.Rounded.Add, contentDescription = "New", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            IconButton(onClick = { load() }, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }

        Row(modifier = Modifier.padding(horizontal = 20.dp).horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            invoiceStatuses.forEach { (key, label) ->
                FilterChip(
                    selected = statusFilter == key,
                    onClick = { statusFilter = key },
                    label = { Text(label) },
                    shape = androidx.compose.foundation.shape.RoundedCornerShape(999.dp),
                    colors = FilterChipDefaults.filterChipColors(
                        selectedContainerColor = MaterialTheme.colorScheme.primary,
                        selectedLabelColor = MaterialTheme.colorScheme.onPrimary,
                    ),
                )
            }
        }

        if (error.isNotBlank()) {
            Column(modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) { ErrorBanner(error, onRetry = { load() }) }
        }

        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (loading) {
                item { FlowCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading invoices…", style = MaterialTheme.typography.bodyMedium) } } }
            } else if (items.isEmpty()) {
                item { EmptyState(icon = Icons.Rounded.Refresh, title = "No invoices", body = "Invoices you create appear here.") }
            } else {
                items(items, key = { it.id }) { inv ->
                    FlowCard(onClick = { selected = inv }) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(inv.number.ifBlank { "Invoice" }, style = MaterialTheme.typography.titleSmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text(inv.counterparty.ifBlank { "—" }, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                Text("Due ${Formats.date(inv.due_date)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                            Column(horizontalAlignment = Alignment.End) {
                                Text(Formats.money(inv.total_cents, inv.currency), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                                Text("Paid ${Formats.money(inv.paid_cents, inv.currency)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                StatusPill(Formats.titleCase(inv.status), if (inv.status == "paid") PillTone.Good else PillTone.Neutral)
                            }
                        }
                        if (inv.status != "paid" && inv.status != "void") {
                            Spacer(Modifier.height(8.dp))
                            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                FlowSecondaryButton(text = "Record payment", onClick = { paySheet = inv; payAmount = Formats.plainAmount(inv.remaining_cents, inv.currency); payError = "" }, modifier = Modifier.weight(1f))
                                if (inv.status == "open") {
                                    FlowSecondaryButton(text = "Void", onClick = {
                                        scope.launch { try { repo.voidInvoice(inv.id); load() } catch (e: ApiException) { error = e.message } }
                                    }, modifier = Modifier.weight(1f))
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    paySheet?.let { inv ->
        ModalBottomSheet(onDismissRequest = { if (!payBusy) paySheet = null }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = null) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp)) {
                Text("Record payment", style = MaterialTheme.typography.headlineMedium)
                Text(inv.number, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                if (payError.isNotBlank()) { ErrorBanner(payError); Spacer(Modifier.height(10.dp)) }
                FlowTextField(value = payAmount, onValueChange = { payAmount = it; payError = "" }, label = "Amount", enabled = !payBusy, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal))
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = payDate, onValueChange = { payDate = it }, label = "Date (YYYY-MM-DD)", enabled = !payBusy)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = payMethod, onValueChange = { payMethod = it }, label = "Method", enabled = !payBusy, placeholder = "bank, card, cash")
                Spacer(Modifier.height(16.dp))
                FlowButton(
                    text = if (payBusy) "Saving…" else "Record payment",
                    loading = payBusy,
                    enabled = !payBusy,
                    onClick = {
                        if (payAmount.toDoubleOrNull() == null) { payError = "Enter a valid amount."; return@FlowButton }
                        val minor = Formats.minorFromMajor(payAmount, inv.currency)
                        payBusy = true
                        payError = ""
                        scope.launch {
                            try {
                                repo.recordPayment(invoiceId = inv.id, amountCents = minor, date = payDate, method = payMethod)
                                paySheet = null
                                load()
                            } catch (e: ApiException) { payError = e.message } finally { payBusy = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!payBusy) paySheet = null }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }

    selected?.let { inv ->
        ModalBottomSheet(onDismissRequest = { selected = null }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = null) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp)) {
                Text(inv.number.ifBlank { "Invoice" }, style = MaterialTheme.typography.headlineMedium)
                Text(inv.counterparty.ifBlank { "—" }, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                KeyValueRow("Status", Formats.titleCase(inv.status))
                DividerLine()
                KeyValueRow("Total", Formats.money(inv.total_cents, inv.currency))
                DividerLine()
                KeyValueRow("Paid", Formats.money(inv.paid_cents, inv.currency))
                DividerLine()
                KeyValueRow("Remaining", Formats.money(inv.remaining_cents, inv.currency))
                DividerLine()
                KeyValueRow("Due", Formats.date(inv.due_date))
                if (inv.status != "paid" && inv.status != "void") {
                    Spacer(Modifier.height(12.dp))
                    FlowSecondaryButton(text = "Record payment", onClick = { selected = null; paySheet = inv; payAmount = Formats.plainAmount(inv.remaining_cents, inv.currency); payError = "" }, modifier = Modifier.fillMaxWidth())
                }
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { selected = null }, modifier = Modifier.fillMaxWidth()) { Text("Close") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }
}
