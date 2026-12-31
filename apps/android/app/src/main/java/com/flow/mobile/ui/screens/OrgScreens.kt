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
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Person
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
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.InvitationView
import com.flow.mobile.data.MemberView
import com.flow.mobile.data.OrgView
import com.flow.mobile.data.ReferenceData
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.FlowTextField
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.SectionHeader
import com.flow.mobile.ui.StatusPill
import kotlinx.coroutines.launch
import java.util.TimeZone

@Composable
private fun ScreenTop(
    title: String,
    subtitle: String,
    onBack: (() -> Unit)?,
    onRefresh: (() -> Unit)? = null,
    refreshing: Boolean = false,
) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (onBack != null) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
        } else {
            Spacer(Modifier.width(8.dp))
        }
        Column(modifier = Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.headlineLarge)
            if (subtitle.isNotBlank()) {
                Text(subtitle, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        if (onRefresh != null) {
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = onRefresh, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

private val inviteRoles = listOf("admin" to "Admin", "manager" to "Manager", "member" to "Member", "viewer" to "Viewer")

@Composable
private fun RefPickerField(
    label: String,
    value: String,
    options: List<Pair<String, String>>,
    enabled: Boolean,
    onPick: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    var open by remember { mutableStateOf(false) }
    val shown = options.firstOrNull { it.first == value }?.second ?: value
    Column(modifier = modifier) {
        Text(label, style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Spacer(Modifier.height(4.dp))
        OutlinedButton(
            onClick = { open = true },
            enabled = enabled && options.isNotEmpty(),
            modifier = Modifier.fillMaxWidth(),
        ) {
            Text(
                shown.ifBlank { "Choose $label" },
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f),
            )
        }
    }
    if (open) {
        AlertDialog(
            onDismissRequest = { open = false },
            title = { Text(label) },
            text = {
                LazyColumn(modifier = Modifier.fillMaxWidth().heightIn(max = 380.dp)) {
                    items(options) { option ->
                        TextButton(
                            onClick = { onPick(option.first); open = false },
                            modifier = Modifier.fillMaxWidth(),
                        ) {
                            Text(option.second, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                    }
                }
            },
            confirmButton = { TextButton(onClick = { open = false }) { Text("Close") } },
        )
    }
}

/** Create an organization for the signed-in account. Used after signup and from Me. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun OrgSetupScreen(
    app: AppContainer,
    onboarding: Boolean = false,
    onBack: (() -> Unit)? = null,
    onDone: () -> Unit = {},
) {
    val scope = rememberCoroutineScope()
    val deviceZone = remember { TimeZone.getDefault().id }
    var name by rememberSaveable { mutableStateOf("") }
    var orgType by rememberSaveable { mutableStateOf("company") }
    var country by rememberSaveable { mutableStateOf("") }
    var currency by rememberSaveable { mutableStateOf("") }
    var timezone by rememberSaveable { mutableStateOf(deviceZone) }
    var location by rememberSaveable { mutableStateOf("") }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var ref by remember { mutableStateOf<ReferenceData?>(null) }
    var refError by remember { mutableStateOf("") }

    LaunchedEffect(Unit) {
        try {
            val r = app.repository.reference()
            ref = r
            if (r.timezones.isNotEmpty() && timezone !in r.timezones) {
                timezone = if ("UTC" in r.timezones) "UTC" else r.timezones.first()
            }
        } catch (_: Exception) {
            refError = "Could not load the country and currency lists. Check your connection and try again."
        }
    }

    val countryOptions = (ref?.countries ?: emptyList()).sortedBy { it.name }.map { it.code to "${it.name} (${it.code})" }
    val currencyOptions = (ref?.currencies ?: emptyList()).sortedBy { it.code }.map { it.code to "${it.code} — ${it.name}" }
    val zoneOptions = (ref?.timezones ?: emptyList()).map { it to it }

    fun submit() {
        if (busy) return
        error = ""
        if (name.trim().isBlank()) { error = "Enter the organization name."; return }
        if (ref == null) { error = refError.ifBlank { "Loading the country and currency lists. Try again." }; return }
        if (country.isBlank()) { error = "Choose a country."; return }
        if (currency.isBlank()) { error = "Choose a currency."; return }
        if (timezone.isBlank()) { error = "Choose a time zone."; return }
        busy = true
        scope.launch {
            try {
                app.repository.createOrganization(
                    name = name,
                    orgType = orgType,
                    country = country.trim().uppercase(),
                    currency = currency.trim().uppercase(),
                    timezone = timezone.trim(),
                    location = location,
                )
                val me = app.repository.me()
                app.signedIn(me)
                onDone()
            } catch (e: ApiException) {
                error = e.message
            } catch (e: Exception) {
                error = "Could not create the organization. Try again."
            } finally {
                busy = false
            }
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .statusBarsPadding()
            .navigationBarsPadding()
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 20.dp),
    ) {
        if (onBack != null) {
            ScreenTop(
                title = if (onboarding) "Set up your company" else "New organization",
                subtitle = if (onboarding) "One last step before your workspace" else "A separate workspace owned by you",
                onBack = onBack,
            )
            Spacer(Modifier.height(8.dp))
        } else {
            Spacer(Modifier.height(28.dp))
            Text("Set up your company", style = MaterialTheme.typography.headlineLarge)
            Text(
                "One last step before your workspace. You become the owner and can add people later.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
            Spacer(Modifier.height(18.dp))
        }

        if (error.isNotBlank() || refError.isNotBlank()) {
            ErrorBanner(error.ifBlank { refError })
            Spacer(Modifier.height(12.dp))
        }

        FlowCard {
            FlowTextField(
                value = name,
                onValueChange = { name = it; error = "" },
                label = "Organization name",
                placeholder = "Acme Inc",
                enabled = !busy,
            )
            Spacer(Modifier.height(12.dp))
            RefPickerField(
                label = "Organization type",
                value = orgType,
                options = listOf(
                    "company" to "Company",
                    "nonprofit" to "Nonprofit",
                    "government" to "Government",
                    "partnership" to "Partnership",
                    "sole_proprietor" to "Sole proprietor",
                    "other" to "Other",
                ),
                enabled = !busy,
                onPick = { orgType = it; error = "" },
            )
            Spacer(Modifier.height(12.dp))
            RefPickerField(
                label = "Country",
                value = country,
                options = countryOptions,
                enabled = !busy,
                onPick = { code ->
                    val oldDefault = ref?.countries?.firstOrNull { it.code == country }?.default_currency.orEmpty()
                    val newDefault = ref?.countries?.firstOrNull { it.code == code }?.default_currency.orEmpty()
                    if (currency.isBlank() || currency == oldDefault) currency = newDefault
                    country = code
                    error = ""
                },
            )
            Spacer(Modifier.height(12.dp))
            RefPickerField(
                label = "Currency",
                value = currency,
                options = currencyOptions,
                enabled = !busy,
                onPick = { currency = it; error = "" },
            )
            Spacer(Modifier.height(12.dp))
            RefPickerField(
                label = "Time zone",
                value = timezone,
                options = zoneOptions,
                enabled = !busy,
                onPick = { timezone = it; error = "" },
            )
            Spacer(Modifier.height(12.dp))
            FlowTextField(
                value = location,
                onValueChange = { location = it; error = "" },
                label = "Location (optional)",
                placeholder = "City or site",
                enabled = !busy,
            )
        }

        Spacer(Modifier.height(18.dp))
        FlowButton(
            text = if (busy) "Creating…" else "Create organization",
            onClick = { submit() },
            loading = busy,
            enabled = !busy,
        )
        Spacer(Modifier.height(28.dp))
    }
}

/** Members and invitations for the active organization. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MembersScreen(
    app: AppContainer,
    myUserId: String,
    onBack: () -> Unit,
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var members by remember { mutableStateOf<List<MemberView>>(emptyList()) }
    var invites by remember { mutableStateOf<List<InvitationView>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }

    var inviteSheet by remember { mutableStateOf(false) }
    var inviteEmail by remember { mutableStateOf("") }
    var inviteRole by remember { mutableStateOf("member") }
    var inviting by remember { mutableStateOf(false) }
    var inviteError by remember { mutableStateOf("") }

    var selected by remember { mutableStateOf<MemberView?>(null) }
    var memberBusy by remember { mutableStateOf(false) }
    var memberError by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try {
                members = repo.members()
                invites = repo.invitations()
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
        ScreenTop(
            title = "Members",
            subtitle = "People and invitations in this organization",
            onBack = onBack,
            onRefresh = { load() },
            refreshing = refreshing,
        )

        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (error.isNotBlank()) item { ErrorBanner(error, onRetry = { load() }) }
            if (notice.isNotBlank()) {
                item {
                    FlowCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Text(notice, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                            TextButton(onClick = { notice = "" }) { Text("OK") }
                        }
                    }
                }
            }
            item {
                FlowButton(
                    text = "Invite a person",
                    onClick = { inviteEmail = ""; inviteRole = "member"; inviteError = ""; inviteSheet = true },
                    icon = Icons.Rounded.Add,
                )
            }

            item { SectionHeader("Members (${members.size})") }
            if (loading) {
                item { FlowCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading members…", style = MaterialTheme.typography.bodyMedium) } } }
            } else if (members.isEmpty()) {
                item { EmptyState(icon = Icons.Rounded.Person, title = "No members yet", body = "Invite people to work with you in this organization.") }
            } else {
                items(members, key = { it.user_id }) { m ->
                    MemberRow(m, isSelf = m.user_id == myUserId) {
                        memberError = ""
                        selected = m
                    }
                }
            }

            item { SectionHeader("Pending invitations") }
            val pending = invites.filter { it.status == "pending" }
            if (pending.isEmpty()) {
                item {
                    FlowCard {
                        Text("No pending invitations.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            } else {
                items(pending, key = { it.id }) { inv -> InvitationRow(inv, onResend = { scope.launch { try { repo.resendInvitation(inv.id); notice = "Invitation sent again to ${inv.email}." } catch (e: ApiException) { error = e.message } } }, onRevoke = { scope.launch { try { repo.revokeInvitation(inv.id); notice = "Invitation revoked."; load() } catch (e: ApiException) { error = e.message } } }) }
            }
        }
    }

    if (inviteSheet) {
        ModalBottomSheet(onDismissRequest = { if (!inviting) inviteSheet = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = null) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp)) {
                Text("Invite a person", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(4.dp))
                Text("We email them a link to join this organization with the role you pick.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(14.dp))
                FlowTextField(
                    value = inviteEmail,
                    onValueChange = { inviteEmail = it; inviteError = "" },
                    label = "Email",
                    placeholder = "name@company.com",
                    enabled = !inviting,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
                )
                Spacer(Modifier.height(12.dp))
                Text("Role", style = MaterialTheme.typography.titleSmall)
                Spacer(Modifier.height(6.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    inviteRoles.forEach { (key, label) ->
                        val chosen = inviteRole == key
                        FilterChip(
                            selected = chosen,
                            onClick = { inviteRole = key },
                            label = { Text(label) },
                            enabled = !inviting,
                            shape = RoundedCornerShape(999.dp),
                            colors = FilterChipDefaults.filterChipColors(
                                selectedContainerColor = MaterialTheme.colorScheme.primary,
                                selectedLabelColor = MaterialTheme.colorScheme.onPrimary,
                            ),
                        )
                    }
                }
                if (inviteError.isNotBlank()) { Spacer(Modifier.height(12.dp)); ErrorBanner(inviteError) }
                Spacer(Modifier.height(16.dp))
                FlowButton(
                    text = if (inviting) "Sending…" else "Send invitation",
                    loading = inviting,
                    enabled = !inviting,
                    onClick = {
                        if (!inviteEmail.contains("@")) { inviteError = "Enter a valid email address."; return@FlowButton }
                        inviting = true
                        inviteError = ""
                        scope.launch {
                            try {
                                repo.invite(inviteEmail, inviteRole)
                                inviteSheet = false
                                notice = "Invitation sent to ${inviteEmail.trim()}."
                                load()
                            } catch (e: ApiException) {
                                inviteError = e.message
                            } finally { inviting = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!inviting) inviteSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }

    selected?.let { m ->
        ModalBottomSheet(onDismissRequest = { if (!memberBusy) selected = null }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = null) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().padding(horizontal = 20.dp, vertical = 18.dp)) {
                Text(m.name.ifBlank { m.email }, style = MaterialTheme.typography.headlineMedium)
                Text(m.email, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                if (memberError.isNotBlank()) { ErrorBanner(memberError); Spacer(Modifier.height(10.dp)) }
                val self = m.user_id == myUserId
                if (!self && m.status == "active") {
                    Text("Change role", style = MaterialTheme.typography.titleSmall)
                    Spacer(Modifier.height(6.dp))
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        inviteRoles.forEach { (key, label) ->
                            val current = m.role == key
                            FilterChip(
                                selected = current,
                                onClick = {
                                    if (memberBusy || current) return@FilterChip
                                    memberBusy = true
                                    memberError = ""
                                    scope.launch {
                                        try {
                                            repo.updateMemberRole(m.user_id, key)
                                            selected = null
                                            notice = "Role updated for ${m.name.ifBlank { m.email }}."
                                            load()
                                        } catch (e: ApiException) { memberError = e.message } finally { memberBusy = false }
                                    }
                                },
                                label = { Text(label) },
                                enabled = !memberBusy,
                                shape = RoundedCornerShape(999.dp),
                                colors = FilterChipDefaults.filterChipColors(
                                    selectedContainerColor = MaterialTheme.colorScheme.primary,
                                    selectedLabelColor = MaterialTheme.colorScheme.onPrimary,
                                ),
                            )
                        }
                    }
                    Spacer(Modifier.height(14.dp))
                }
                if (!self && m.status == "active") {
                    FlowSecondaryButton(
                        text = if (memberBusy) "Working…" else "Suspend member",
                        enabled = !memberBusy,
                        modifier = Modifier.fillMaxWidth(),
                        onClick = {
                            memberBusy = true; memberError = ""
                            scope.launch {
                                try { repo.suspendMember(m.user_id); selected = null; notice = "Member suspended."; load() } catch (e: ApiException) { memberError = e.message } finally { memberBusy = false }
                            }
                        },
                    )
                    Spacer(Modifier.height(8.dp))
                }
                if (!self && m.status != "active") {
                    FlowSecondaryButton(
                        text = if (memberBusy) "Working…" else "Restore member",
                        enabled = !memberBusy,
                        modifier = Modifier.fillMaxWidth(),
                        onClick = {
                            memberBusy = true; memberError = ""
                            scope.launch {
                                try { repo.restoreMember(m.user_id); selected = null; notice = "Member restored."; load() } catch (e: ApiException) { memberError = e.message } finally { memberBusy = false }
                            }
                        },
                    )
                    Spacer(Modifier.height(8.dp))
                }
                if (!self) {
                    FlowSecondaryButton(
                        text = if (memberBusy) "Working…" else "Remove member",
                        enabled = !memberBusy,
                        modifier = Modifier.fillMaxWidth(),
                        onClick = {
                            memberBusy = true; memberError = ""
                            scope.launch {
                                try { repo.removeMember(m.user_id); selected = null; notice = "Member removed."; load() } catch (e: ApiException) { memberError = e.message } finally { memberBusy = false }
                            }
                        },
                    )
                    Spacer(Modifier.height(8.dp))
                }
                TextButton(onClick = { if (!memberBusy) selected = null }, modifier = Modifier.fillMaxWidth()) { Text("Close") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }
}

@Composable
private fun MemberRow(m: MemberView, isSelf: Boolean, onClick: () -> Unit) {
    FlowCard(onClick = onClick) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    (m.name.ifBlank { m.email }).let { if (isSelf) "$it (you)" else it },
                    style = MaterialTheme.typography.titleSmall,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    listOf(m.email, Formats.roleLabel(m.role).ifBlank { m.role.ifBlank { "Member" } }).filter { it.isNotBlank() }.joinToString(" · "),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 2,
                )
            }
            if (m.status.isNotBlank() && m.status != "active") {
                StatusPill(Formats.titleCase(m.status), PillTone.Warn)
            } else {
                StatusPill(m.role_label.ifBlank { Formats.roleLabel(m.role).ifBlank { "Member" } }, PillTone.Neutral)
            }
        }
    }
}

@Composable
private fun InvitationRow(inv: InvitationView, onResend: () -> Unit, onRevoke: () -> Unit) {
    FlowCard {
        Column(modifier = Modifier.fillMaxWidth()) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Column(modifier = Modifier.weight(1f)) {
                    Text(inv.email.ifBlank { "Invite link" }, style = MaterialTheme.typography.titleSmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    Text(
                        "Role: ${inv.role_label.ifBlank { inviteRoles.firstOrNull { it.first == inv.role_key }?.second ?: inv.role_key.ifBlank { "Member" } }} · expires ${Formats.date(inv.expires_at.take(10))}",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
                StatusPill(Formats.titleCase(inv.status), PillTone.Warn)
            }
            if (inv.email.isNotBlank()) {
                Spacer(Modifier.height(6.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    TextButton(onClick = onResend) { Text("Send again") }
                    TextButton(onClick = onRevoke) { Text("Revoke", color = MaterialTheme.colorScheme.error, fontWeight = FontWeight.SemiBold) }
                }
            }
        }
    }
}

/** Organization profile and settings for the active company. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun OrganizationScreen(
    app: AppContainer,
    onBack: () -> Unit,
    onSaved: () -> Unit = {},
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var org by remember { mutableStateOf<OrgView?>(null) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }
    var ref by remember { mutableStateOf<ReferenceData?>(null) }
    var refError by remember { mutableStateOf("") }

    var name by remember { mutableStateOf("") }
    var legalName by remember { mutableStateOf("") }
    var orgType by remember { mutableStateOf("") }
    var country by remember { mutableStateOf("") }
    var currency by remember { mutableStateOf("") }
    var timezone by remember { mutableStateOf("") }
    var location by remember { mutableStateOf("") }
    var taxId by remember { mutableStateOf("") }
    var regNo by remember { mutableStateOf("") }
    var address by remember { mutableStateOf("") }
    var saving by remember { mutableStateOf(false) }

    fun apply(o: OrgView) {
        org = o
        name = o.name
        legalName = o.legal_name
        orgType = o.org_type
        country = o.country
        currency = o.currency
        timezone = o.timezone
        location = o.location
        taxId = o.tax_id
        regNo = o.registration_number
        address = o.address
    }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try { apply(repo.organization()) } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
        }
    }

    fun loadRef() {
        scope.launch {
            try { ref = repo.reference(); refError = "" } catch (_: Exception) {
                refError = "Could not load the country, currency, and time-zone lists. Pull to refresh."
            }
        }
    }

    LaunchedEffect(Unit) { load(); loadRef() }

    val countryOptions = (ref?.countries ?: emptyList()).sortedBy { it.name }.map { it.code to "${it.name} (${it.code})" }
    val currencyOptions = (ref?.currencies ?: emptyList()).sortedBy { it.code }.map { it.code to "${it.code} — ${it.name}" }
    val zoneOptions = (ref?.timezones ?: emptyList()).map { it to it }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(bottom = 24.dp)) {
        ScreenTop(title = "Organization", subtitle = "Company profile and billing identity", onBack = onBack, onRefresh = { load(); loadRef() }, refreshing = refreshing)
        Column(modifier = Modifier.padding(horizontal = 20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            if (error.isNotBlank() || refError.isNotBlank()) ErrorBanner(error.ifBlank { refError }, onRetry = { load(); loadRef() })
            if (notice.isNotBlank()) {
                FlowCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(notice, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                        TextButton(onClick = { notice = "" }) { Text("OK") }
                    }
                }
            }
            if (loading) {
                FlowCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading organization…", style = MaterialTheme.typography.bodyMedium) } }
            } else if (org != null) {
                FlowCard {
                    Text(org?.name.orEmpty(), style = MaterialTheme.typography.titleLarge)
                    Text("Slug: ${org?.slug.orEmpty()}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    Spacer(Modifier.height(4.dp))
                    Text("Changes are recorded in the audit log. Only owners and admins can change the company profile.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                }
                FlowCard {
                    FlowTextField(value = name, onValueChange = { name = it }, label = "Organization name", enabled = !saving)
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(value = legalName, onValueChange = { legalName = it }, label = "Legal name", enabled = !saving)
                    Spacer(Modifier.height(12.dp))
                    RefPickerField(label = "Organization type", value = orgType, options = listOf("company" to "Company", "nonprofit" to "Nonprofit", "government" to "Government", "partnership" to "Partnership", "sole_proprietor" to "Sole proprietor", "other" to "Other"), enabled = !saving, onPick = { orgType = it })
                    Spacer(Modifier.height(12.dp))
                    RefPickerField(
                        label = "Country",
                        value = country,
                        options = countryOptions,
                        enabled = !saving,
                        onPick = { code ->
                            val oldDefault = ref?.countries?.firstOrNull { it.code == country }?.default_currency.orEmpty()
                            val newDefault = ref?.countries?.firstOrNull { it.code == code }?.default_currency.orEmpty()
                            if (currency.isBlank() || currency == oldDefault) currency = newDefault
                            country = code
                        },
                    )
                    Spacer(Modifier.height(12.dp))
                    RefPickerField(
                        label = "Currency",
                        value = currency,
                        options = currencyOptions,
                        enabled = !saving,
                        onPick = { currency = it },
                    )
                    Spacer(Modifier.height(12.dp))
                    RefPickerField(
                        label = "Time zone",
                        value = timezone,
                        options = zoneOptions,
                        enabled = !saving,
                        onPick = { timezone = it },
                    )
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(value = location, onValueChange = { location = it }, label = "Location", enabled = !saving)
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(value = taxId, onValueChange = { taxId = it }, label = "Tax ID", enabled = !saving)
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(value = regNo, onValueChange = { regNo = it }, label = "Registration number", enabled = !saving)
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(value = address, onValueChange = { address = it }, label = "Address", enabled = !saving, singleLine = false, minLines = 2)
                }
                FlowButton(
                    text = if (saving) "Saving…" else "Save changes",
                    loading = saving,
                    enabled = !saving,
                    onClick = {
                        if (name.trim().isBlank()) { error = "Organization name is required."; return@FlowButton }
                        if (country.isBlank()) { error = "Choose a country."; return@FlowButton }
                        if (currency.isBlank()) { error = "Choose a currency."; return@FlowButton }
                        if (timezone.isBlank()) { error = "Choose a time zone."; return@FlowButton }
                        saving = true
                        error = ""
                        scope.launch {
                            try {
                                val updated = repo.updateOrganization(
                                    mapOf(
                                        "name" to name.trim(),
                                        "legal_name" to legalName.trim(),
                                        "org_type" to orgType.trim(),
                                        "country" to country.trim().uppercase(),
                                        "currency" to currency.trim().uppercase(),
                                        "timezone" to timezone.trim(),
                                        "location" to location.trim(),
                                        "tax_id" to taxId.trim(),
                                        "registration_number" to regNo.trim(),
                                        "address" to address.trim(),
                                    ),
                                )
                                apply(updated)
                                notice = "Organization saved."
                                onSaved()
                            } catch (e: ApiException) {
                                error = e.message
                            } finally { saving = false }
                        }
                    },
                )
            }
        }
    }
}
