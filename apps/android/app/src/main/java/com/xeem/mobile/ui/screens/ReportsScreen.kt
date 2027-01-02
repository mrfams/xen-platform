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
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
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
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.ReportRow
import com.xeem.mobile.data.TrialBalance
import com.xeem.mobile.ui.EmptyState
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.StatusPill
import kotlinx.coroutines.launch

@Composable
fun ReportsScreen(app: AppContainer, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var mode by remember { mutableStateOf("tb") }
    var tb by remember { mutableStateOf<TrialBalance?>(null) }
    var raw by remember { mutableStateOf("") }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    val asOf = java.time.LocalDate.now().toString()
    val from = java.time.LocalDate.now().withDayOfMonth(1).toString()
    val to = asOf

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                when (mode) {
                    "tb" -> tb = repo.trialBalance(asOf)
                    "pl" -> raw = repo.plRange(from, to)
                    "bs" -> raw = repo.balanceSheet(asOf)
                    "aging" -> raw = repo.aging()
                }
            } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
        }
    }
    LaunchedEffect(mode) { loading = true; load() }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("Reports", style = MaterialTheme.typography.headlineLarge)
                Text("Trial balance, P&L, balance sheet, aging", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = { load() }, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        Row(modifier = Modifier.padding(horizontal = 20.dp).horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            FilterChip(selected = mode == "tb", onClick = { mode = "tb" }, label = { Text("Trial balance") })
            FilterChip(selected = mode == "pl", onClick = { mode = "pl" }, label = { Text("P&L") })
            FilterChip(selected = mode == "bs", onClick = { mode = "bs" }, label = { Text("Balance sheet") })
            FilterChip(selected = mode == "aging", onClick = { mode = "aging" }, label = { Text("Aging") })
        }
        if (error.isNotBlank()) {
            Column(modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) { ErrorBanner(error, onRetry = { load() }) }
        }
        when (mode) {
            "tb" -> {
                val data = tb
                if (data != null) {
                    Row(modifier = Modifier.padding(horizontal = 20.dp), verticalAlignment = Alignment.CenterVertically) {
                        Text("As of $asOf", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.weight(1f))
                        StatusPill(if (data.balanced) "Balanced" else "Unbalanced", if (data.balanced) PillTone.Good else PillTone.Bad)
                    }
                    Spacer(Modifier.height(4.dp))
                }
                LazyColumn(
                    modifier = Modifier.weight(1f),
                    contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
                    verticalArrangement = Arrangement.spacedBy(6.dp),
                ) {
                    if (loading) {
                        item { XeemCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading report…", style = MaterialTheme.typography.bodyMedium) } } }
                    } else if (data == null || data.rows.isEmpty()) {
                        item { EmptyState(icon = Icons.Rounded.Refresh, title = "No data", body = "No posted entries yet.") }
                    } else {
                        items(data.rows, key = { it.code }) { r: ReportRow ->
                            XeemCard(contentPadding = PaddingValues(horizontal = 14.dp, vertical = 10.dp)) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text("${r.code} ${r.name}".trim(), style = MaterialTheme.typography.titleSmall, maxLines = 1)
                                        Text(r.type, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                    }
                                    Column(horizontalAlignment = Alignment.End) {
                                        Text("D ${Formats.money(r.debit_cents, null)}", style = MaterialTheme.typography.bodySmall)
                                        Text("C ${Formats.money(r.credit_cents, null)}", style = MaterialTheme.typography.bodySmall)
                                    }
                                }
                            }
                        }
                        item {
                            XeemCard {
                                Row { Text("Total debit", style = MaterialTheme.typography.titleSmall, modifier = Modifier.weight(1f)); Text(Formats.money(data.total_debit_cents, null), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold) }
                                Row { Text("Total credit", style = MaterialTheme.typography.titleSmall, modifier = Modifier.weight(1f)); Text(Formats.money(data.total_credit_cents, null), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold) }
                            }
                        }
                    }
                }
            }
            else -> {
                LazyColumn(
                    modifier = Modifier.weight(1f),
                    contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
                ) {
                    if (loading) {
                        item { XeemCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } } }
                    } else {
                        item {
                            XeemCard {
                                Text(prettyReport(raw).ifBlank { "No data." }, style = MaterialTheme.typography.bodySmall)
                            }
                        }
                    }
                }
            }
        }
    }
}

private fun prettyReport(raw: String): String {
    val t = raw.trim()
    if (t.isEmpty()) return ""
    return try {
        if (t.startsWith("{")) org.json.JSONObject(t).toString(2) else if (t.startsWith("[")) org.json.JSONArray(t).toString(2) else t
    } catch (_: Exception) { t }
}
