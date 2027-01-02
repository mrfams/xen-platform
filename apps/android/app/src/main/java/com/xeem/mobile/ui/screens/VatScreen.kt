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
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Refresh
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
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.VATFiling
import com.xeem.mobile.ui.EmptyState
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemSecondaryButton
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.StatusPill
import kotlinx.coroutines.launch

@Composable
fun VatScreen(app: AppContainer, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var items by remember { mutableStateOf<List<VATFiling>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try { items = repo.vatFilings() } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
        }
    }
    LaunchedEffect(Unit) { load() }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("VAT returns", style = MaterialTheme.typography.headlineLarge)
                Text("Draft and file returns", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = { load() }, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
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
                item { XeemCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } } }
            } else if (items.isEmpty()) {
                item { EmptyState(icon = Icons.Rounded.Refresh, title = "No returns", body = "VAT returns appear here.") }
            } else {
                items(items, key = { it.id }) { v ->
                    XeemCard {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text("${v.from} – ${v.to}", style = MaterialTheme.typography.titleSmall)
                                Text("Output ${Formats.money(v.output_cents, null)} · Input ${Formats.money(v.input_cents, null)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                            Column(horizontalAlignment = Alignment.End) {
                                Text(Formats.money(v.net_cents, null), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                                StatusPill(Formats.titleCase(v.status), if (v.status == "filed") PillTone.Good else PillTone.Neutral)
                            }
                        }
                        if (v.status != "filed") {
                            Spacer(Modifier.height(8.dp))
                            XeemSecondaryButton(text = "File", onClick = { scope.launch { try { repo.fileVATFiling(v.id); load() } catch (e: ApiException) { error = e.message } } }, modifier = Modifier.fillMaxWidth())
                        }
                    }
                }
            }
        }
    }
}
