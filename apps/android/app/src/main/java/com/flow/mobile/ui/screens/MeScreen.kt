package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.automirrored.rounded.Logout
import androidx.compose.material.icons.rounded.AccountBalance
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.Phone
import androidx.compose.material3.AlertDialog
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
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.unit.dp
import com.flow.mobile.BuildConfig
import com.flow.mobile.data.ApiException
import android.content.Intent
import android.net.Uri
import androidx.compose.ui.platform.LocalContext
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.OrgMembership
import com.flow.mobile.ui.DividerLine
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.FlowTextField
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.InitialsAvatar
import com.flow.mobile.ui.KeyValueRow
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.SectionHeader
import com.flow.mobile.ui.StatusPill
import com.flow.mobile.ui.main.MainUiState
import com.flow.mobile.ui.main.MainViewModel
import kotlinx.coroutines.launch

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MeScreen(
    app: AppContainer,
    vm: MainViewModel,
    state: MainUiState,
    modifier: Modifier = Modifier,
    onOpenMembers: () -> Unit = {},
    onOpenEmployees: () -> Unit = {},
    onOpenStructure: () -> Unit = {},
    onOpenInvoices: () -> Unit = {},
    onOpenBills: () -> Unit = {},
    onOpenJournals: () -> Unit = {},
    onOpenReports: () -> Unit = {},
    onOpenPayRuns: () -> Unit = {},
    onOpenExpenses: () -> Unit = {},
    onOpenLeaveTeam: () -> Unit = {},
    onOpenTimesheets: () -> Unit = {},
    onOpenVat: () -> Unit = {},
    onOpenPeriods: () -> Unit = {},
    onOpenBankAccounts: () -> Unit = {},
    onOpenUnmatched: () -> Unit = {},
    onOpenDocuments: () -> Unit = {},
    onOpenOnboarding: () -> Unit = {},
    onOpenSettings: () -> Unit = {},
    onOpenAging: () -> Unit = {},
    onOpenOrganization: () -> Unit = {},
    onOpenNewOrg: () -> Unit = {},
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    val emp = state.employee
    val me = state.me
    val themeMode by app.themeMode.collectAsState()

    var orgs by remember { mutableStateOf<List<OrgMembership>>(emptyList()) }
    var orgSheet by remember { mutableStateOf(false) }
    var switching by remember { mutableStateOf("") }
    var switchError by remember { mutableStateOf("") }

    var editSheet by remember { mutableStateOf(false) }
    var phone by remember { mutableStateOf("") }
    var emergency by remember { mutableStateOf("") }
    var savingContact by remember { mutableStateOf(false) }
    var contactError by remember { mutableStateOf("") }

    var bankSheet by remember { mutableStateOf(false) }
    var holder by remember { mutableStateOf("") }
    var routing by remember { mutableStateOf("") }
    var account by remember { mutableStateOf("") }
    var bankBusy by remember { mutableStateOf(false) }
    var bankError by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }

    var confirmSignOut by remember { mutableStateOf(false) }

    LaunchedEffect(me?.tenant_id) {
        try { orgs = repo.organizations() } catch (_: Exception) { /* single org or offline */ }
    }

    LazyColumn(
        modifier = modifier.fillMaxSize().statusBarsPadding(),
        contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 10.dp, bottom = 30.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        item {
            Column {
                Text("Me", style = MaterialTheme.typography.headlineLarge)
                Spacer(Modifier.height(2.dp))
                Text(
                    listOf(state.orgName.takeIf { it.isNotBlank() }, Formats.roleLabel(me?.role.orEmpty()).takeIf { me?.role?.isNotBlank() == true })
                        .filterNotNull().joinToString(" · ").ifBlank { "Your profile and settings" },
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
        }

        if (state.error.isNotBlank()) item { ErrorBanner(state.error, onRetry = { vm.refresh() }) }
        if (notice.isNotBlank()) {
            item {
                FlowCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(notice, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                        TextButton(onClick = { notice = "" }) { Text("OK") }
                    }
                }
            }
        }

        // Profile
        item {
            FlowCard {
                val name = listOf(emp?.first_name.orEmpty(), emp?.last_name.orEmpty()).joinToString(" ").trim()
                    .ifBlank { me?.name.orEmpty().ifBlank { "Your profile" } }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    InitialsAvatar(
                        text = if (emp != null) Formats.initials(emp.first_name, emp.last_name) else Formats.initials(me?.name.orEmpty(), ""),
                        size = 54,
                    )
                    Spacer(Modifier.width(14.dp))
                    Column(modifier = Modifier.weight(1f)) {
                        Text(name, style = MaterialTheme.typography.titleLarge)
                        if (!emp?.job_title.isNullOrBlank()) {
                            Text(emp?.job_title.orEmpty(), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                        Text(
                            me?.email.orEmpty().ifBlank { emp?.email.orEmpty() },
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    if (!emp?.status.isNullOrBlank()) StatusPill(statusLabel(emp?.status.orEmpty()), statusTone(emp?.status.orEmpty()))
                }
                if (emp == null || emp.id.isBlank()) {
                    Spacer(Modifier.height(12.dp))
                    Text(
                        "Your login is not linked to a staff record yet. Ask your HR admin to link it to see leave, payslips and clock-in.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                } else {
                    Spacer(Modifier.height(12.dp))
                    DividerLine()
                    KeyValueRow("Employee number", emp.employee_number.ifBlank { "—" })
                    DividerLine()
                    KeyValueRow("Start date", Formats.date(emp.start_date))
                }
            }
        }

        // Organization: switch, members, settings, create
        item { SectionHeader("Organization") }
        item {
            FlowCard {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Column(modifier = Modifier.weight(1f)) {
                        Text(state.orgName.ifBlank { "Current organization" }, style = MaterialTheme.typography.titleSmall)
                        Text(
                            listOf(me?.role?.let { Formats.roleLabel(it) }.orEmpty(), me?.organization?.country.orEmpty())
                                .filter { it.isNotBlank() }.joinToString(" · ").ifBlank { "Your workspace" },
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                    StatusPill("Current", PillTone.Accent)
                }
                Spacer(Modifier.height(10.dp))
                DividerLine()
                val canManagePeople = state.isManager || state.isAdmin
                if (canManagePeople) {
                    MenuRow("People", "Members, invitations, employees, terms, and job details") { onOpenEmployees() }
                    DividerLine()
                    MenuRow("Departments & locations", "Structure for this organization") { onOpenStructure() }
                    DividerLine()
                    MenuRow("Invoices", "Accounts receivable") { onOpenInvoices() }
                    DividerLine()
                    MenuRow("Bills", "Accounts payable") { onOpenBills() }
                    DividerLine()
                    MenuRow("Journals", "Manual and posted journals") { onOpenJournals() }
                    DividerLine()
                    MenuRow("Reports", "Trial balance and more") { onOpenReports() }
                    DividerLine()
                    MenuRow("Pay runs", "Calculate, approve, and post") { onOpenPayRuns() }
                    DividerLine()
                    MenuRow("Expenses", "Expense claims") { onOpenExpenses() }
                    DividerLine()
                    MenuRow("Team leave", "Approve or reject requests") { onOpenLeaveTeam() }
                    DividerLine()
                    MenuRow("Timesheets", "Review and approve") { onOpenTimesheets() }
                    DividerLine()
                    MenuRow("VAT returns", "Draft and file") { onOpenVat() }
                    DividerLine()
                    MenuRow("Month close", "Periods and lock") { onOpenPeriods() }
                    DividerLine()
                    MenuRow("Bank accounts", "Cash and bank") { onOpenBankAccounts() }
                    DividerLine()
                    MenuRow("Unmatched lines", "Bank lines to reconcile") { onOpenUnmatched() }
                    DividerLine()
                    MenuRow("Documents", "Records and expiry") { onOpenDocuments() }
                    DividerLine()
                    MenuRow("Onboarding", "New-hire checklists and steps") { onOpenOnboarding() }
                    DividerLine()
                    MenuRow("Settings", "Company, appearance, keys and connections") { onOpenSettings() }
                    DividerLine()
                    MenuRow("Aging", "Unpaid invoices and bills by age") { onOpenAging() }
                    DividerLine()
                }
                if (state.isAdmin) {
                    MenuRow("Organization settings", "Company name, legal details, country and currency") { onOpenOrganization() }
                    DividerLine()
                    val ctx = LocalContext.current
                    val wb = BuildConfig.WEB_BASE_URL.trimEnd('/')
                    fun openWeb(path: String) { ctx.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse("$wb/$path"))) }
                    MenuRow("Hiring (web)", "Job postings and candidates") { openWeb("hiring") }
                    DividerLine()
                    MenuRow("Cases (web)", "Employee cases and discipline") { openWeb("cases") }
                    DividerLine()
                    MenuRow("Policies (web)", "Company policies") { openWeb("policies") }
                    DividerLine()
                    MenuRow("Growth (web)", "Goals and reviews") { openWeb("growth") }
                    DividerLine()
                    MenuRow("Learning (web)", "Courses and training") { openWeb("learning") }
                    DividerLine()
                    MenuRow("Settlement (web)", "Final pay and settlements") { openWeb("settlement") }
                    DividerLine()
                    MenuRow("Statements (web)", "Financial statements") { openWeb("statements") }
                    DividerLine()
                    MenuRow("Payments (web)", "Payment runs") { openWeb("payments") }
                    DividerLine()
                    MenuRow("Access admin (web)", "Roles and permissions") { openWeb("access") }
                    DividerLine()
                    MenuRow("Rules (web)", "Business rules") { openWeb("rules") }
                    DividerLine()
                    MenuRow("Workflows (web)", "Approval workflows") { openWeb("workflows") }
                    DividerLine()
                    MenuRow("Packs (web)", "Template packs") { openWeb("packs") }
                    DividerLine()
                    MenuRow("Agents (web)", "AI agents") { openWeb("agents") }
                    DividerLine()
                    MenuRow("Import (web)", "Data import") { openWeb("settings/import") }
                    DividerLine()
                    MenuRow("SSO (web)", "Single sign-on") { openWeb("settings/sso") }
                    DividerLine()
                    MenuRow("Restore (web)", "Restore data") { openWeb("restore") }
                    DividerLine()
                }
                MenuRow("Create organization", "A new separate company owned by you") { onOpenNewOrg() }
                if (orgs.size > 1) {
                    DividerLine()
                    MenuRow("Switch organization", "You have ${orgs.size} companies") { switchError = ""; orgSheet = true }
                }
            }
        }

        // Contact
        if (emp != null && emp.id.isNotBlank()) {
            item { SectionHeader("Contact") }
            item {
                FlowCard {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text("Personal contact", style = MaterialTheme.typography.titleSmall, modifier = Modifier.weight(1f))
                        IconButton(onClick = {
                            phone = emp.phone
                            emergency = emp.emergency_contact
                            contactError = ""
                            editSheet = true
                        }) {
                            Icon(Icons.Rounded.Edit, contentDescription = "Edit contact", tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(19.dp))
                        }
                    }
                    KeyValueRow("Phone", emp.phone.ifBlank { "Not set" })
                    DividerLine()
                    KeyValueRow("Emergency contact", emp.emergency_contact.ifBlank { "Not set" })
                    Spacer(Modifier.height(4.dp))
                    Text(
                        "You can edit your own phone and emergency contact. Other changes go through HR.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }

            // Bank
            item { SectionHeader("Bank") }
            item {
                FlowCard {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Box(
                            modifier = Modifier
                                .size(40.dp)
                                .clip(RoundedCornerShape(12.dp))
                                .background(MaterialTheme.colorScheme.primaryContainer),
                            contentAlignment = Alignment.Center,
                        ) {
                            Icon(Icons.Rounded.AccountBalance, contentDescription = null, tint = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.size(20.dp))
                        }
                        Spacer(Modifier.width(12.dp))
                        Column(modifier = Modifier.weight(1f)) {
                            Text("Pay account", style = MaterialTheme.typography.titleSmall)
                            Text(
                                if (emp.bank_last4.isNotBlank()) "Account ending •••• ${emp.bank_last4}" else "No bank details on file",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                    Spacer(Modifier.height(14.dp))
                    FlowSecondaryButton(
                        text = "Request bank change",
                        onClick = {
                            holder = ""
                            routing = ""
                            account = ""
                            bankError = ""
                            bankSheet = true
                        },
                        modifier = Modifier.fillMaxWidth(),
                    )
                    Spacer(Modifier.height(8.dp))
                    Text(
                        "Flow stores only the last 4 digits. HR must approve the change before it applies.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }

            // Documents
            item { SectionHeader("Documents") }
            item {
                val docs = state.self?.documents ?: emptyList()
                if (docs.isEmpty()) {
                    FlowCard {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(Icons.Rounded.Description, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(20.dp))
                            Spacer(Modifier.width(10.dp))
                            Text("No documents on file.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                    }
                } else {
                    Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                        docs.forEach { d ->
                            FlowCard(contentPadding = PaddingValues(horizontal = 16.dp, vertical = 12.dp)) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text(d.title.ifBlank { Formats.titleCase(d.doc_type).ifBlank { "Document" } }, style = MaterialTheme.typography.titleSmall)
                                        if (!d.expiry_date.isNullOrBlank()) {
                                            Text(
                                                "Expires ${Formats.date(d.expiry_date)}",
                                                style = MaterialTheme.typography.bodySmall,
                                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                            )
                                        } else if (!d.doc_type.isNullOrBlank()) {
                                            Text(Formats.titleCase(d.doc_type), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                        }
                                    }
                                    val days = d.days_to_expiry
                                    if (days != null && days <= 30) {
                                        StatusPill(
                                            if (days < 0) "Expired" else "Expires in ${days}d",
                                            if (days < 0) PillTone.Bad else PillTone.Warn,
                                        )
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }

        // Appearance
        item { SectionHeader("Appearance") }
        item {
            FlowCard {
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

        // Server & about
        item { SectionHeader("About") }
        item {
            FlowCard {
                KeyValueRow("Server", app.session.serverUrl)
                DividerLine()
                KeyValueRow("App version", BuildConfig.VERSION_NAME)
                DividerLine()
                KeyValueRow("Account", me?.email.orEmpty().ifBlank { app.session.email.ifBlank { "—" } })
            }
        }

        // Sign out
        item {
            FlowSecondaryButton(
                text = "Sign out",
                onClick = { confirmSignOut = true },
                icon = Icons.AutoMirrored.Rounded.Logout,
                modifier = Modifier.fillMaxWidth(),
            )
        }
    }

    // ---- sheets ----

    if (orgSheet) {
        ModalBottomSheet(
            onDismissRequest = { if (switching.isBlank()) orgSheet = false },
            containerColor = MaterialTheme.colorScheme.surface,
            dragHandle = null,
        ) {
            Column(
                modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 18.dp),
            ) {
                Text("Switch organization", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text(
                    "You stay signed in. Your data switches to the chosen organization.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(14.dp))
                if (switchError.isNotBlank()) {
                    ErrorBanner(switchError)
                    Spacer(Modifier.height(12.dp))
                }
                orgs.forEach { o ->
                    val active = o.tenant_id == me?.tenant_id
                    FlowCard(
                        modifier = Modifier.padding(bottom = 10.dp),
                        containerColor = if (active) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surfaceContainer,
                        onClick = {
                            if (!active && switching.isBlank()) {
                                switching = o.tenant_id
                                switchError = ""
                                vm.switchOrg(o.tenant_id) { err ->
                                    switching = ""
                                    if (err != null) switchError = err else orgSheet = false
                                }
                            }
                        },
                    ) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(o.name.ifBlank { "Organization" }, style = MaterialTheme.typography.titleSmall)
                                Text(
                                    listOf(Formats.roleLabel(o.role), o.country.takeIf { it.isNotBlank() }, o.currency.takeIf { it.isNotBlank() })
                                        .filterNotNull().joinToString(" · "),
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                            }
                            if (switching == o.tenant_id) {
                                CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                            } else if (active) {
                                StatusPill("Current", PillTone.Accent)
                            }
                        }
                    }
                }
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (switching.isBlank()) orgSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Close") }
            }
        }
    }

    if (editSheet) {
        ModalBottomSheet(
            onDismissRequest = { if (!savingContact) editSheet = false },
            containerColor = MaterialTheme.colorScheme.surface,
            dragHandle = null,
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .navigationBarsPadding()
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 20.dp, vertical = 18.dp),
            ) {
                Text("Edit contact", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text("Only these two fields can be edited by you.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(16.dp))
                FlowTextField(
                    value = phone,
                    onValueChange = { phone = it; contactError = "" },
                    label = "Phone number",
                    placeholder = "+220 700 0000",
                    enabled = !savingContact,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone),
                )
                Spacer(Modifier.height(14.dp))
                FlowTextField(
                    value = emergency,
                    onValueChange = { emergency = it; contactError = "" },
                    label = "Emergency contact",
                    placeholder = "Name and phone number",
                    enabled = !savingContact,
                    singleLine = false,
                    minLines = 2,
                )
                if (contactError.isNotBlank()) {
                    Spacer(Modifier.height(12.dp))
                    ErrorBanner(contactError)
                }
                Spacer(Modifier.height(18.dp))
                FlowButton(
                    text = if (savingContact) "Saving…" else "Save changes",
                    loading = savingContact,
                    onClick = {
                        savingContact = true
                        contactError = ""
                        scope.launch {
                            try {
                                repo.updateSelf(phone, emergency)
                                editSheet = false
                                vm.refresh()
                                notice = "Contact details saved."
                            } catch (e: ApiException) {
                                contactError = e.message
                            } finally { savingContact = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!savingContact) editSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }

    if (bankSheet) {
        ModalBottomSheet(
            onDismissRequest = { if (!bankBusy) bankSheet = false },
            containerColor = MaterialTheme.colorScheme.surface,
            dragHandle = null,
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .navigationBarsPadding()
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 20.dp, vertical = 18.dp),
            ) {
                Text("Request bank change", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text(
                    "Enter the full numbers. Flow keeps only the last 4 digits and sends the request to HR for approval.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(16.dp))
                FlowTextField(
                    value = holder,
                    onValueChange = { holder = it; bankError = "" },
                    label = "Account holder",
                    enabled = !bankBusy,
                    singleLine = false,
                    minLines = 1,
                )
                Spacer(Modifier.height(12.dp))
                FlowTextField(
                    value = routing,
                    onValueChange = { routing = it.filter { ch -> ch.isLetterOrDigit() }; bankError = "" },
                    label = "Routing / branch number",
                    placeholder = "Full number",
                    enabled = !bankBusy,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                )
                Spacer(Modifier.height(12.dp))
                FlowTextField(
                    value = account,
                    onValueChange = { account = it.filter { ch -> ch.isLetterOrDigit() }; bankError = "" },
                    label = "Account number",
                    placeholder = "Full number",
                    enabled = !bankBusy,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                )
                if (bankError.isNotBlank()) {
                    Spacer(Modifier.height(12.dp))
                    ErrorBanner(bankError)
                }
                Spacer(Modifier.height(18.dp))
                FlowButton(
                    text = if (bankBusy) "Sending…" else "Send request",
                    loading = bankBusy,
                    enabled = !bankBusy,
                    onClick = {
                        if (holder.trim().isBlank()) { bankError = "Enter the account holder name."; return@FlowButton }
                        if (routing.length < 4) { bankError = "Enter the full routing number."; return@FlowButton }
                        if (account.length < 4) { bankError = "Enter the full account number."; return@FlowButton }
                        val empId = emp?.id.orEmpty()
                        if (empId.isBlank()) { bankError = "No employee record is linked to your login."; return@FlowButton }
                        bankBusy = true
                        bankError = ""
                        scope.launch {
                            try {
                                repo.bankChange(empId, holder, routing.takeLast(4), account.takeLast(4))
                                bankSheet = false
                                notice = "Bank change request sent to HR. It applies after approval."
                            } catch (e: ApiException) {
                                bankError = e.message
                            } finally { bankBusy = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!bankBusy) bankSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }

    if (confirmSignOut) {
        AlertDialog(
            onDismissRequest = { confirmSignOut = false },
            title = { Text("Sign out?") },
            text = { Text("You will need your email and password to sign in again. Punches not yet synced stay saved on this phone only until you sign back in.") },
            confirmButton = {
                TextButton(onClick = {
                    confirmSignOut = false
                    vm.signOut()
                }) { Text("Sign out", color = MaterialTheme.colorScheme.error, fontWeight = FontWeight.SemiBold) }
            },
            dismissButton = { TextButton(onClick = { confirmSignOut = false }) { Text("Cancel") } },
        )
    }
}

@Composable
private fun MenuRow(title: String, subtitle: String, onClick: () -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth().clickable(onClick = onClick).padding(vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.titleSmall)
            Text(subtitle, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}
