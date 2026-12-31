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
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.ApiKey
import com.flow.mobile.data.Connector
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.StatusPill
import kotlinx.coroutines.launch

@Composable
fun SettingsScreen(app: AppContainer, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var keys by remember { mutableStateOf<List<ApiKey>>(emptyList()) }
    var connectors by remember { mutableStateOf<List<Connector>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                keys = repo.apiKeys()
                connectors = repo.connectors()
            } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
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
                Text("Settings", style = MaterialTheme.typography.headlineLarge)
                Text("API keys and connectors", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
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
                item { FlowCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } } }
            } else {
                item { Text("API keys", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold) }
                if (keys.isEmpty()) {
                    item { EmptyState(icon = Icons.Rounded.Refresh, title = "No keys", body = "API keys appear here.") }
                } else {
                    items(keys, key = { it.id }) { k ->
                        FlowCard {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(k.name, style = MaterialTheme.typography.titleSmall)
                                    Text(k.scopes.joinToString(", "), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                    Text("Created ${Formats.date(k.created_at)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                                StatusPill(if (k.revoked) "Revoked" else "Active", if (k.revoked) PillTone.Bad else PillTone.Good)
                            }
                            if (!k.revoked) {
                                Spacer(Modifier.height(8.dp))
                                FlowSecondaryButton(text = "Revoke", onClick = { scope.launch { try { repo.revokeApiKey(k.id); load() } catch (e: ApiException) { error = e.message } } }, modifier = Modifier.fillMaxWidth())
                            }
                        }
                    }
                }
                item { Spacer(Modifier.height(8.dp)); Text("Connectors", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold) }
                if (connectors.isEmpty()) {
                    item { EmptyState(icon = Icons.Rounded.Refresh, title = "No connectors", body = "Connectors appear here.") }
                } else {
                    items(connectors, key = { it.kind }) { c ->
                        FlowCard {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(c.kind, style = MaterialTheme.typography.titleSmall)
                                    Text(c.name, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                                StatusPill(Formats.titleCase(c.status), if (c.status == "connected") PillTone.Good else PillTone.Neutral)
                            }
                        }
                    }
                }
            }
        }
    }
}
