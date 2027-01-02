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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.xeem.mobile.BuildConfig
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.ApiKey
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.Connector
import com.xeem.mobile.data.OrgView
import com.xeem.mobile.ui.DividerLine
import com.xeem.mobile.ui.EmptyState
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemSecondaryButton
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.KeyValueRow
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.SectionHeader
import com.xeem.mobile.ui.StatusPill
import kotlinx.coroutines.launch

@Composable
fun SettingsScreen(
    app: AppContainer,
    onBack: () -> Unit,
    onOpenOrganization: () -> Unit = {},
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var keys by remember { mutableStateOf<List<ApiKey>>(emptyList()) }
    var connectors by remember { mutableStateOf<List<Connector>>(emptyList()) }
    var org by remember { mutableStateOf<OrgView?>(null) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    val themeMode by app.themeMode.collectAsState()
    val me = remember { app.session.cachedMe() }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                org = try { repo.organization() } catch (_: Exception) { null }
                keys = try { repo.apiKeys() } catch (_: Exception) { emptyList() }
                connectors = try { repo.connectors() } catch (_: Exception) { emptyList() }
            } catch (e: ApiException) {
                error = e.message
            } finally {
                loading = false
                refreshing = false
            }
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
                Text("Company, appearance, keys and connections", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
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
            } else {
                item { SectionHeader("Organization") }
                item {
                    XeemCard {
                        val o = org
                        if (o == null) {
                            Text("Organization details could not be loaded.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        } else {
                            Text(o.name.ifBlank { "Organization" }, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold)
                            Spacer(Modifier.height(6.dp))
                            KeyValueRow("Country", o.country.ifBlank { "Not set" })
                            DividerLine()
                            KeyValueRow("Currency", o.currency.ifBlank { "Not set" })
                            DividerLine()
                            KeyValueRow("Time zone", o.timezone.ifBlank { "Not set" })
                            if (o.location.isNotBlank()) {
                                DividerLine()
                                KeyValueRow("Location", o.location)
                            }
                        }
                        Spacer(Modifier.height(10.dp))
                        XeemSecondaryButton(text = "Edit organization details", onClick = onOpenOrganization, modifier = Modifier.fillMaxWidth())
                    }
                }

                item { SectionHeader("Account") }
                item {
                    XeemCard {
                        KeyValueRow("Email", me?.email.orEmpty().ifBlank { "—" })
                        DividerLine()
                        KeyValueRow("Role", Formats.roleLabel(me?.role.orEmpty()).ifBlank { "—" })
                        DividerLine()
                        KeyValueRow("Organization", me?.organization?.name.orEmpty().ifBlank { org?.name.orEmpty().ifBlank { "—" } })
                    }
                }

                item { SectionHeader("Appearance") }
                item {
                    XeemCard {
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            listOf("system" to "System", "light" to "Light", "dark" to "Dark").forEach { (key, label) ->
                                val selected = themeMode == key
                                FilterChip(
                                    selected = selected,
                                    onClick = { app.setThemeMode(key) },
                                    label = { Text(label) },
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
                        }
                    }
                }

                item { SectionHeader("API keys") }
                if (keys.isEmpty()) {
                    item { EmptyState(icon = Icons.Rounded.Refresh, title = "No API keys", body = "Create API keys on the web app under Settings, then they show here.") }
                } else {
                    items(keys, key = { it.id }) { k ->
                        XeemCard {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(k.name.ifBlank { "API key" }, style = MaterialTheme.typography.titleSmall)
                                    Text(k.scopes.joinToString(", "), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                    Text("Created ${Formats.date(k.created_at)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                                StatusPill(if (k.revoked) "Revoked" else "Active", if (k.revoked) PillTone.Bad else PillTone.Good)
                            }
                            if (!k.revoked) {
                                Spacer(Modifier.height(8.dp))
                                XeemSecondaryButton(
                                    text = "Revoke",
                                    onClick = {
                                        scope.launch {
                                            try { repo.revokeApiKey(k.id); load() } catch (e: ApiException) { error = e.message }
                                        }
                                    },
                                    modifier = Modifier.fillMaxWidth(),
                                )
                            }
                        }
                    }
                }

                item { SectionHeader("Connectors") }
                if (connectors.isEmpty()) {
                    item { EmptyState(icon = Icons.Rounded.Refresh, title = "No connectors", body = "Connect your bank, payroll or messaging tools to see them here.") }
                } else {
                    items(connectors, key = { it.kind }) { c ->
                        XeemCard {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text(Formats.titleCase(c.kind), style = MaterialTheme.typography.titleSmall)
                                    Text(c.name, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                                StatusPill(Formats.titleCase(c.status), if (c.status == "connected") PillTone.Good else PillTone.Neutral)
                            }
                        }
                    }
                }

                item { SectionHeader("About") }
                item {
                    XeemCard {
                        KeyValueRow("Server", app.session.serverUrl)
                        DividerLine()
                        KeyValueRow("App version", BuildConfig.VERSION_NAME)
                    }
                }
            }
        }
    }
}
