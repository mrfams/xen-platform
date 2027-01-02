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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.BottomSheetDefaults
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
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.Journal
import com.xeem.mobile.ui.DividerLine
import com.xeem.mobile.ui.EmptyState
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemSecondaryButton
import com.xeem.mobile.ui.XeemTextField
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.KeyValueRow
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.StatusPill
import kotlinx.coroutines.launch

private val journalStatuses = listOf("" to "All", "draft" to "Draft", "posted" to "Posted", "reversed" to "Reversed")

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun JournalsScreen(app: AppContainer, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var items by remember { mutableStateOf<List<Journal>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var selected by remember { mutableStateOf<Journal?>(null) }
    var query by rememberSaveable { mutableStateOf("") }
    var statusFilter by rememberSaveable { mutableStateOf("") }
    var currency by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                items = repo.journals()
                try { currency = repo.me().organization?.currency.orEmpty() } catch (_: Exception) { }
            } catch (e: ApiException) {
                error = e.message
            } finally {
                loading = false
                refreshing = false
            }
        }
    }
    LaunchedEffect(Unit) { load() }

    val q = query.trim().lowercase()
    val filtered = items.filter { j ->
        val matchesQuery = q.isBlank() ||
            j.number.lowercase().contains(q) ||
            j.memo.lowercase().contains(q) ||
            j.date.lowercase().contains(q) ||
            j.lines.any { it.account_code.lowercase().contains(q) || it.memo.lowercase().contains(q) }
        val matchesStatus = statusFilter.isBlank() || j.status.equals(statusFilter, ignoreCase = true)
        matchesQuery && matchesStatus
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
                Text("Journals", style = MaterialTheme.typography.headlineLarge)
                Text("Manual and posted journal entries", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = { load() }, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }

        Column(modifier = Modifier.padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            if (error.isNotBlank()) ErrorBanner(error, onRetry = { load() })
            XeemTextField(
                value = query,
                onValueChange = { query = it },
                label = "Search journals",
                placeholder = "Number, memo, date, or account",
            )
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                journalStatuses.forEach { (key, label) ->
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
        }

        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (loading) {
                item { XeemCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading journals…", style = MaterialTheme.typography.bodyMedium) } } }
            } else if (filtered.isEmpty()) {
                item {
                    EmptyState(
                        icon = Icons.Rounded.Refresh,
                        title = if (items.isEmpty()) "No journals" else "No matches",
                        body = if (items.isEmpty()) "Journal entries appear here." else "Try a different search or status filter.",
                    )
                }
            } else {
                items(filtered, key = { it.id }) { j ->
                    XeemCard(onClick = { selected = j }) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(j.number.ifBlank { "Journal" }, style = MaterialTheme.typography.titleSmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                Text(j.memo.ifBlank { "—" }, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant, maxLines = 2)
                                Text(listOf(Formats.date(j.date), "${j.lines.size} lines").filter { it.isNotBlank() }.joinToString(" · "), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                            Column(horizontalAlignment = Alignment.End) {
                                Text(Formats.money(j.total_debit_cents, currency.ifBlank { null }), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                                StatusPill(Formats.titleCase(j.status), if (j.status == "posted") PillTone.Good else PillTone.Neutral)
                            }
                        }
                        if (j.status != "posted" && j.status != "reversed") {
                            Spacer(Modifier.height(8.dp))
                            XeemSecondaryButton(text = "Post journal", onClick = { scope.launch { try { repo.postJournal(j.id); load() } catch (e: ApiException) { error = e.message } } }, modifier = Modifier.fillMaxWidth())
                        }
                        if (j.status == "posted") {
                            Spacer(Modifier.height(8.dp))
                            XeemSecondaryButton(text = "Reverse journal", onClick = { scope.launch { try { repo.reverseJournal(j.id); load() } catch (e: ApiException) { error = e.message } } }, modifier = Modifier.fillMaxWidth())
                        }
                    }
                }
            }
        }
    }

    selected?.let { j ->
        ModalBottomSheet(onDismissRequest = { selected = null }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Column(modifier = Modifier.weight(1f)) {
                        Text(j.number.ifBlank { "Journal" }, style = MaterialTheme.typography.headlineMedium)
                        Text(j.memo.ifBlank { "No memo" }, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    StatusPill(Formats.titleCase(j.status), if (j.status == "posted") PillTone.Good else PillTone.Neutral)
                }
                Spacer(Modifier.height(12.dp))
                KeyValueRow("Date", Formats.date(j.date))
                DividerLine()
                KeyValueRow("Total debit", Formats.money(j.total_debit_cents, currency.ifBlank { null }))
                Spacer(Modifier.height(12.dp))
                Text("Lines", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                Spacer(Modifier.height(6.dp))
                if (j.lines.isEmpty()) {
                    Text("No lines returned.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                } else {
                    j.lines.forEach { l ->
                        Column(modifier = Modifier.fillMaxWidth().padding(vertical = 8.dp)) {
                            Row(verticalAlignment = Alignment.Top) {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(l.account_code.ifBlank { "Account" }, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.Medium)
                                    if (l.memo.isNotBlank()) {
                                        Text(l.memo, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                    }
                                }
                                Column(horizontalAlignment = Alignment.End) {
                                    if (l.debit_cents != 0L) {
                                        Text("Dr ${Formats.money(l.debit_cents, currency.ifBlank { null })}", style = MaterialTheme.typography.bodyMedium)
                                    }
                                    if (l.credit_cents != 0L) {
                                        Text("Cr ${Formats.money(l.credit_cents, currency.ifBlank { null })}", style = MaterialTheme.typography.bodyMedium)
                                    }
                                }
                            }
                        }
                        DividerLine()
                    }
                }
                Spacer(Modifier.height(10.dp))
                TextButton(onClick = { selected = null }, modifier = Modifier.fillMaxWidth()) { Text("Close") }
            }
        }
    }
}
