package com.xeem.mobile.ui.screens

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
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.automirrored.rounded.Logout
import androidx.compose.material.icons.rounded.AccountBalance
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.ScrollableTabRow
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.xeem.mobile.BuildConfig
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.OrgMembership
import com.xeem.mobile.ui.DividerLine
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemButton
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemSecondaryButton
import com.xeem.mobile.ui.XeemTextField
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.InitialsAvatar
import com.xeem.mobile.ui.KeyValueRow
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.SectionHeader
import com.xeem.mobile.ui.StatusPill
import com.xeem.mobile.ui.main.MainUiState
import com.xeem.mobile.ui.main.MainViewModel
import kotlinx.coroutines.launch

private val ME_TABS = listOf("User", "Organization", "Documents", "More")

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MeScreen(
    app: AppContainer,
    vm: MainViewModel,
    state: MainUiState,
    modifier: Modifier = Modifier,
    onOpenNewOrg: () -> Unit = {},
    people: List<MoreEntry> = emptyList(),
    money: List<MoreEntry> = emptyList(),
    ops: List<MoreEntry> = emptyList(),
    settings: List<MoreEntry> = emptyList(),
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    val emp = state.employee
    val me = state.me
    val themeMode by app.themeMode.collectAsState()

    var tab by rememberSaveable { mutableIntStateOf(0) }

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

    Column(modifier = modifier.fillMaxSize().statusBarsPadding()) {
        Column(modifier = Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 10.dp, bottom = 4.dp)) {
            Text("Me", style = MaterialTheme.typography.headlineLarge)
            Spacer(Modifier.height(2.dp))
            Text(
                listOf(state.orgName.takeIf { it.isNotBlank() }, Formats.roleLabel(me?.role.orEmpty()).takeIf { me?.role?.isNotBlank() == true })
                    .filterNotNull().joinToString(" · ").ifBlank { "Your profile and settings" },
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }

        if (state.error.isNotBlank()) {
            Box(modifier = Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 4.dp)) {
                ErrorBanner(state.error, onRetry = { vm.refresh() })
            }
        }
        if (notice.isNotBlank()) {
            Box(modifier = Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 4.dp)) {
                XeemCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(notice, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                        TextButton(onClick = { notice = "" }) { Text("OK") }
                    }
                }
            }
        }

        ScrollableTabRow(
            selectedTabIndex = tab,
            edgePadding = 12.dp,
            containerColor = MaterialTheme.colorScheme.background,
        ) {
            ME_TABS.forEachIndexed { index, label ->
                Tab(
                    selected = tab == index,
                    onClick = { tab = index },
                    text = { Text(label, style = MaterialTheme.typography.titleSmall) },
                )
            }
        }

        when (tab) {
            0 -> LazyColumn(
                modifier = Modifier.weight(1f).fillMaxWidth(),
                contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 14.dp, bottom = 30.dp),
                verticalArrangement = Arrangement.spacedBy(14.dp),
            ) {
                // Profile
                item {
                    XeemCard {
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
                            DividerLine()
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Text("Contact", style = MaterialTheme.typography.titleSmall, modifier = Modifier.weight(1f))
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
                }

                // Bank
                if (emp != null && emp.id.isNotBlank()) {
                    item { SectionHeader("Bank") }
                    item {
                        XeemCard {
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
                            XeemSecondaryButton(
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
                                "Xeem stores only the last 4 digits. HR must approve the change before it applies.",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    }
                }

                // Appearance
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

                // About
                item { SectionHeader("About") }
                item {
                    XeemCard {
                        KeyValueRow("Server", app.session.serverUrl)
                        DividerLine()
                        KeyValueRow("App version", BuildConfig.VERSION_NAME)
                        DividerLine()
                        KeyValueRow("Account", me?.email.orEmpty().ifBlank { app.session.email.ifBlank { "—" } })
                    }
                }

                // Sign out
                item {
                    XeemSecondaryButton(
                        text = "Sign out",
                        onClick = { confirmSignOut = true },
                        icon = Icons.AutoMirrored.Rounded.Logout,
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
            }

            1 -> LazyColumn(
                modifier = Modifier.weight(1f).fillMaxWidth(),
                contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 14.dp, bottom = 30.dp),
                verticalArrangement = Arrangement.spacedBy(14.dp),
            ) {
                item { SectionHeader("Organization") }
                item {
                    XeemCard {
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
                        MenuRow("Create organization", "A new separate company owned by you") { onOpenNewOrg() }
                        if (orgs.size > 1) {
                            DividerLine()
                            MenuRow("Switch organization", "You have ${orgs.size} companies") { switchError = ""; orgSheet = true }
                        }
                    }
                }
            }

            2 -> LazyColumn(
                modifier = Modifier.weight(1f).fillMaxWidth(),
                contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 14.dp, bottom = 30.dp),
                verticalArrangement = Arrangement.spacedBy(14.dp),
            ) {
                item { SectionHeader("Documents") }
                item {
                    val docs = state.self?.documents ?: emptyList()
                    if (docs.isEmpty()) {
                        XeemCard {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Icon(Icons.Rounded.Description, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(20.dp))
                                Spacer(Modifier.width(10.dp))
                                Text("No documents on file.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                        }
                    } else {
                        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                            docs.forEach { d ->
                                XeemCard(contentPadding = PaddingValues(horizontal = 16.dp, vertical = 12.dp)) {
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

            else -> MoreContent(
                people = people,
                money = money,
                ops = ops,
                settings = settings,
                modifier = Modifier.weight(1f),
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
                    XeemCard(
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
                XeemTextField(
                    value = phone,
                    onValueChange = { phone = it; contactError = "" },
                    label = "Phone number",
                    placeholder = "+220 700 0000",
                    enabled = !savingContact,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Phone),
                )
                Spacer(Modifier.height(14.dp))
                XeemTextField(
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
                XeemButton(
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
                    "Enter the full numbers. Xeem keeps only the last 4 digits and sends the request to HR for approval.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
                Spacer(Modifier.height(16.dp))
                XeemTextField(
                    value = holder,
                    onValueChange = { holder = it; bankError = "" },
                    label = "Account holder",
                    enabled = !bankBusy,
                    singleLine = false,
                    minLines = 1,
                )
                Spacer(Modifier.height(12.dp))
                XeemTextField(
                    value = routing,
                    onValueChange = { routing = it.filter { ch -> ch.isLetterOrDigit() }; bankError = "" },
                    label = "Routing / branch number",
                    placeholder = "Full number",
                    enabled = !bankBusy,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                )
                Spacer(Modifier.height(12.dp))
                XeemTextField(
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
                XeemButton(
                    text = if (bankBusy) "Sending…" else "Send request",
                    loading = bankBusy,
                    enabled = !bankBusy,
                    onClick = {
                        if (holder.trim().isBlank()) { bankError = "Enter the account holder name."; return@XeemButton }
                        if (routing.length < 4) { bankError = "Enter the full routing number."; return@XeemButton }
                        if (account.length < 4) { bankError = "Enter the full account number."; return@XeemButton }
                        val empId = emp?.id.orEmpty()
                        if (empId.isBlank()) { bankError = "No employee record is linked to your login."; return@XeemButton }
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
