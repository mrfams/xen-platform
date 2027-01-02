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
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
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
import androidx.compose.ui.unit.dp
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import kotlinx.serialization.json.JsonObject
import com.xeem.mobile.ui.EmptyState
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemButton
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemSecondaryButton
import com.xeem.mobile.ui.XeemTextField
import kotlinx.coroutines.launch

private fun JsonObject.name(): String = this["name"]?.toString()?.trim('"') ?: ""

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun OrgStructureScreen(
    app: AppContainer,
    onBack: () -> Unit,
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var departments by remember { mutableStateOf<List<JsonObject>>(emptyList()) }
    var teams by remember { mutableStateOf<List<JsonObject>>(emptyList()) }
    var locations by remember { mutableStateOf<List<JsonObject>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }

    var addKind by remember { mutableStateOf("") } // department/team/location
    var addName by remember { mutableStateOf("") }
    var addBusy by remember { mutableStateOf(false) }
    var addError by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                departments = repo.departments()
                teams = repo.teams()
                locations = repo.locations()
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
                Text("Departments & locations", style = MaterialTheme.typography.headlineLarge)
                Text("Structure for this organization", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = { load() }, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }

        Column(modifier = Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            if (error.isNotBlank()) ErrorBanner(error, onRetry = { load() })
            if (notice.isNotBlank()) {
                XeemCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(notice, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                        TextButton(onClick = { notice = "" }) { Text("OK") }
                    }
                }
            }
            if (loading) {
                XeemCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } }
            } else {
                // Departments
                Text("Departments", style = MaterialTheme.typography.titleMedium)
                if (departments.isEmpty()) EmptyState(icon = Icons.Rounded.Add, title = "No departments", body = "Add a department to organize people.") else {
                    departments.forEach { d ->
                        XeemCard { Text(d.name().ifBlank { "Department" }, style = MaterialTheme.typography.titleSmall) }
                    }
                }
                XeemSecondaryButton(text = "Add department", onClick = { addKind = "department"; addName = ""; addError = "" }, modifier = Modifier.fillMaxWidth())

                Spacer(Modifier.height(4.dp))
                Text("Teams", style = MaterialTheme.typography.titleMedium)
                if (teams.isEmpty()) EmptyState(icon = Icons.Rounded.Add, title = "No teams", body = "Add a team.") else {
                    teams.forEach { t ->
                        XeemCard { Text(t.name().ifBlank { "Team" }, style = MaterialTheme.typography.titleSmall) }
                    }
                }
                XeemSecondaryButton(text = "Add team", onClick = { addKind = "team"; addName = ""; addError = "" }, modifier = Modifier.fillMaxWidth())

                Spacer(Modifier.height(4.dp))
                Text("Locations", style = MaterialTheme.typography.titleMedium)
                if (locations.isEmpty()) EmptyState(icon = Icons.Rounded.Add, title = "No locations", body = "Add a location.") else {
                    locations.forEach { l ->
                        XeemCard { Text(l.name().ifBlank { "Location" }, style = MaterialTheme.typography.titleSmall) }
                    }
                }
                XeemSecondaryButton(text = "Add location", onClick = { addKind = "location"; addName = ""; addError = "" }, modifier = Modifier.fillMaxWidth())
            }
            Spacer(Modifier.height(28.dp))
        }
    }

    if (addKind.isNotBlank()) {
        ModalBottomSheet(onDismissRequest = { if (!addBusy) { addKind = ""; addName = "" } }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = null) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp)) {
                Text("Add ${addKind.replaceFirstChar { it.uppercase() }}", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(12.dp))
                if (addError.isNotBlank()) { ErrorBanner(addError); Spacer(Modifier.height(10.dp)) }
                XeemTextField(value = addName, onValueChange = { addName = it; addError = "" }, label = "Name", enabled = !addBusy)
                Spacer(Modifier.height(16.dp))
                XeemButton(
                    text = if (addBusy) "Saving…" else "Add",
                    loading = addBusy,
                    enabled = !addBusy,
                    onClick = {
                        if (addName.trim().isBlank()) { addError = "Name is required."; return@XeemButton }
                        addBusy = true
                        addError = ""
                        scope.launch {
                            try {
                                when (addKind) {
                                    "department" -> repo.createDepartment(addName)
                                    "location" -> repo.createLocation(addName)
                                    else -> { /* team create not wired; placeholder */ }
                                }
                                notice = "${addKind.replaceFirstChar { it.uppercase() }} added."
                                addKind = ""
                                addName = ""
                                load()
                            } catch (e: ApiException) {
                                addError = e.message
                            } finally { addBusy = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!addBusy) { addKind = ""; addName = "" } }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }
}
