package com.xeem.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.BottomSheetDefaults
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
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
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.Employee
import com.xeem.mobile.data.OnboardStep
import com.xeem.mobile.ui.EmptyState
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemButton
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemSelect
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.SelectOption
import com.xeem.mobile.ui.StatusPill
import kotlinx.coroutines.launch

private val standardSteps = listOf(
    "hr_contract" to "Signed employment contract",
    "hr_identity" to "Checked identity and right to work",
    "fin_tax" to "Collected tax and payroll details",
    "fin_bank" to "Collected bank details",
    "it_equipment" to "Issued equipment and accounts",
    "mgr_induction" to "Finished team induction",
)

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun OnboardingScreen(app: AppContainer, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var items by remember { mutableStateOf<List<OnboardStep>>(emptyList()) }
    var employees by remember { mutableStateOf<List<Employee>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }

    var startOpen by remember { mutableStateOf(false) }
    var pickedEmployee by remember { mutableStateOf("") }
    var pickedSteps by remember { mutableStateOf(standardSteps.map { it.first }.toSet()) }
    var creating by remember { mutableStateOf(false) }
    var createError by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                items = repo.onboardingSteps()
                try { employees = repo.employees() } catch (_: Exception) { }
            } catch (e: ApiException) {
                error = e.message
            } finally {
                loading = false
                refreshing = false
            }
        }
    }
    LaunchedEffect(Unit) { load() }

    val empName = employees.associate { it.id to (it.fullName.ifBlank { it.email }) }
    val grouped = items.groupBy { it.employee_id }
    val orderedGroups = grouped.entries.sortedBy { entry -> empName[entry.key].orEmpty().lowercase() }
    val employeeOptions = employees.filter { it.status != "exited" && it.status != "terminated" }
        .sortedBy { it.fullName.lowercase() }
        .map { SelectOption(it.id, it.fullName.ifBlank { it.email }, listOf(it.job_title, it.worker_type).filter { s -> s.isNotBlank() }.joinToString(" · ")) }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("Onboarding", style = MaterialTheme.typography.headlineLarge)
                Text("New-hire checklists", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = { load() }, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        if (error.isNotBlank()) {
            Column(modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) { ErrorBanner(error, onRetry = { load() }) }
        }
        if (notice.isNotBlank()) {
            Column(modifier = Modifier.padding(horizontal = 20.dp, vertical = 6.dp)) {
                XeemCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(notice, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                        TextButton(onClick = { notice = "" }) { Text("OK") }
                    }
                }
            }
        }
        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            item {
                XeemCard {
                    Text("What this is", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                    Spacer(Modifier.height(4.dp))
                    Text(
                        "A checklist of steps a new person must finish. Pending steps block setting the person to Active. Mark steps done as they finish, or skip steps that do not apply.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
            item {
                XeemButton(
                    text = "Start a checklist",
                    onClick = {
                        pickedEmployee = employeeOptions.firstOrNull()?.key.orEmpty()
                        pickedSteps = standardSteps.map { it.first }.toSet()
                        createError = ""
                        startOpen = true
                    },
                )
            }
            if (loading) {
                item { XeemCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } } }
            } else if (orderedGroups.isEmpty()) {
                item { EmptyState(icon = Icons.Rounded.CheckCircle, title = "No checklists yet", body = "Start a checklist for a new employee. You can mark each step done as it finishes.") }
            } else {
                orderedGroups.forEach { (employeeId, steps) ->
                    val name = empName[employeeId]?.ifBlank { "Employee" } ?: "Employee"
                    val doneCount = steps.count { it.status == "done" || it.status == "skipped" }
                    item {
                        Row(modifier = Modifier.fillMaxWidth().padding(top = 6.dp), verticalAlignment = Alignment.CenterVertically) {
                            Text(name, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
                            StatusPill("$doneCount/${steps.size} done", if (doneCount == steps.size) PillTone.Good else PillTone.Neutral)
                        }
                    }
                    steps.sortedBy { it.step_key }.forEach { s ->
                        item(key = s.id) {
                            val finished = s.status == "done" || s.status == "skipped"
                            XeemCard {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text(s.label.ifBlank { Formats.titleCase(s.step_key) }, style = MaterialTheme.typography.titleSmall, color = if (finished) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.onSurface)
                                        if (s.due_date.isNotBlank()) {
                                            Text("Due ${Formats.date(s.due_date)}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                        }
                                    }
                                    StatusPill(
                                        if (s.status == "skipped") "Skipped" else Formats.titleCase(s.status),
                                        if (s.status == "done") PillTone.Good else if (s.status == "skipped") PillTone.Neutral else PillTone.Warn,
                                    )
                                }
                                if (!finished) {
                                    Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                                        TextButton(onClick = {
                                            scope.launch {
                                                try {
                                                    repo.setOnboardingStep(s.employee_id, s.step_key, s.label, s.due_date, "skipped")
                                                    load()
                                                } catch (e: ApiException) { error = e.message }
                                            }
                                        }) { Text("Skip") }
                                        TextButton(onClick = {
                                            scope.launch {
                                                try {
                                                    repo.setOnboardingStep(s.employee_id, s.step_key, s.label, s.due_date, "done")
                                                    load()
                                                } catch (e: ApiException) { error = e.message }
                                            }
                                        }) { Text("Mark done", fontWeight = FontWeight.SemiBold) }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    if (startOpen) {
        ModalBottomSheet(onDismissRequest = { if (!creating) startOpen = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = { BottomSheetDefaults.DragHandle() }) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)) {
                Text("Start a checklist", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text("Pick the person, then pick the steps to add with status Pending.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                if (createError.isNotBlank()) { ErrorBanner(createError); Spacer(Modifier.height(10.dp)) }
                if (employeeOptions.isEmpty()) {
                    Text("No active employees to onboard. Add an employee first.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                } else {
                    XeemSelect(
                        label = "Employee",
                        value = pickedEmployee,
                        options = employeeOptions,
                        onPick = { pickedEmployee = it; createError = "" },
                        enabled = !creating,
                        searchable = employeeOptions.size > 8,
                    )
                    Spacer(Modifier.height(14.dp))
                    Text("Steps", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                    standardSteps.forEach { (key, label) ->
                        val checked = key in pickedSteps
                        Row(
                            modifier = Modifier.fillMaxWidth().clickable(enabled = !creating) {
                                pickedSteps = if (checked) pickedSteps - key else pickedSteps + key
                                createError = ""
                            }.padding(vertical = 2.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Checkbox(checked = checked, onCheckedChange = { on ->
                                pickedSteps = if (on) pickedSteps + key else pickedSteps - key
                            }, enabled = !creating)
                            Text(label, style = MaterialTheme.typography.bodyMedium)
                        }
                    }
                }
                Spacer(Modifier.height(16.dp))
                XeemButton(
                    text = if (creating) "Creating…" else "Create checklist",
                    loading = creating,
                    enabled = !creating && employeeOptions.isNotEmpty(),
                    onClick = {
                        if (pickedEmployee.isBlank()) { createError = "Choose an employee."; return@XeemButton }
                        if (pickedSteps.isEmpty()) { createError = "Pick at least one step."; return@XeemButton }
                        creating = true
                        createError = ""
                        scope.launch {
                            try {
                                standardSteps.filter { it.first in pickedSteps }.forEach { (key, label) ->
                                    repo.setOnboardingStep(pickedEmployee, key, label, "", "pending")
                                }
                                startOpen = false
                                notice = "Checklist created."
                                load()
                            } catch (e: ApiException) {
                                createError = e.message
                            } catch (_: Exception) {
                                createError = "Could not create the checklist. Try again."
                            } finally { creating = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!creating) startOpen = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
            }
        }
    }
}
