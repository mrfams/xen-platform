package com.flow.mobile.ui.main

import android.content.Intent
import android.net.Uri
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Chat
import androidx.compose.material.icons.outlined.Home
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.Payments
import androidx.compose.material.icons.outlined.Person
import androidx.compose.material.icons.outlined.Schedule
import androidx.compose.material.icons.outlined.WbSunny
import androidx.compose.material.icons.rounded.Chat
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.Notifications
import androidx.compose.material.icons.rounded.Payments
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material.icons.rounded.Schedule
import androidx.compose.material.icons.rounded.WbSunny
import androidx.compose.material3.Badge
import androidx.compose.material3.BadgedBox
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.flow.mobile.BuildConfig
import com.flow.mobile.data.AppContainer
import com.flow.mobile.ui.chat.ChatTabScreen
import com.flow.mobile.ui.screens.MeScreen
import com.flow.mobile.ui.screens.MoreEntry
import com.flow.mobile.ui.screens.MoreScreen
import com.flow.mobile.ui.screens.PayScreen
import com.flow.mobile.ui.screens.TimeScreen
import com.flow.mobile.ui.screens.TodayScreen
import com.flow.mobile.ui.screens.WaitingScreen

private enum class Tab(val label: String, val icon: ImageVector, val selectedIcon: ImageVector) {
    HOME("Home", Icons.Outlined.Home, Icons.Rounded.Home),
    CHAT("Chat", Icons.Outlined.Chat, Icons.Rounded.Chat),
    WAITING("Waiting", Icons.Outlined.Notifications, Icons.Rounded.Notifications),
    ME("Me", Icons.Outlined.Person, Icons.Rounded.Person),
}

@Composable
fun MainShell(
    app: AppContainer,
    onOpenChat: (String?) -> Unit,
    onOpenLeave: () -> Unit,
    onOpenPayslip: (String) -> Unit,
    onOpenTimesheet: (String) -> Unit,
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
    val vm: MainViewModel = viewModel(
        factory = viewModelFactory { initializer { MainViewModel(app) } },
    )
    val state by vm.state.collectAsState()
    var tab by rememberSaveable { mutableIntStateOf(0) }
    var showMore by rememberSaveable { mutableStateOf(false) }
    var showTime by rememberSaveable { mutableStateOf(false) }
    var showPay by rememberSaveable { mutableStateOf(false) }
    val lifecycleOwner = LocalLifecycleOwner.current

    BackHandler(enabled = showMore) { showMore = false }
    BackHandler(enabled = showTime) { showTime = false }
    BackHandler(enabled = showPay) { showPay = false }

    DisposableEffect(lifecycleOwner) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME) {
                vm.refresh()
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }

    val ctx = LocalContext.current
    val imeVisible = WindowInsets.ime.getBottom(LocalDensity.current) > 0
    val hideBottomBar = Tab.entries[tab] == Tab.CHAT && imeVisible
    val wb = BuildConfig.WEB_BASE_URL.trimEnd('/')
    fun openWeb(path: String) { ctx.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse("$wb/$path"))) }

    if (showTime) {
        TimeScreen(
            state = state,
            modifier = Modifier.fillMaxSize().padding(0.dp),
            onRefresh = { vm.refresh() },
            onClockIn = { vm.clockIn() },
            onClockOut = { vm.clockOut() },
            onOpenTimesheet = onOpenTimesheet,
            onDismissMessage = { vm.clearMessage() },
            onBack = { showTime = false },
        )
        return
    }
    if (showPay) {
        PayScreen(
            state = state,
            modifier = Modifier.fillMaxSize(),
            onRefresh = { vm.refresh() },
            onOpenPayslip = onOpenPayslip,
            onBack = { showPay = false },
        )
        return
    }
    if (showMore) {
        val canManage = state.isManager || state.isAdmin
        val people = if (canManage) listOf(
            MoreEntry("People", "Members, invitations, employees, terms, and job details") { onOpenEmployees() },
            MoreEntry("Departments & locations", "Structure for this organization") { onOpenStructure() },
        ) else emptyList()
        val money = if (canManage) listOf(
            MoreEntry("Invoices", "Accounts receivable") { onOpenInvoices() },
            MoreEntry("Bills", "Accounts payable") { onOpenBills() },
            MoreEntry("Journals", "Manual and posted journals") { onOpenJournals() },
            MoreEntry("Reports", "Trial balance and more") { onOpenReports() },
            MoreEntry("Pay runs", "Calculate, approve, and post") { onOpenPayRuns() },
            MoreEntry("Expenses", "Expense claims") { onOpenExpenses() },
            MoreEntry("VAT returns", "Draft and file") { onOpenVat() },
            MoreEntry("Month close", "Periods and lock") { onOpenPeriods() },
            MoreEntry("Bank accounts", "Cash and bank") { onOpenBankAccounts() },
            MoreEntry("Unmatched lines", "Bank lines to reconcile") { onOpenUnmatched() },
            MoreEntry("Aging", "Unpaid invoices and bills by age") { onOpenAging() },
        ) else emptyList()
        val ops = buildList {
            add(MoreEntry("Time", "Clock in, hours and timesheets") { showMore = false; showTime = true })
            add(MoreEntry("Pay", "Payslips and pay details") { showMore = false; showPay = true })
            if (canManage) {
                add(MoreEntry("Team leave", "Approve or reject requests") { onOpenLeaveTeam() })
                add(MoreEntry("Timesheets", "Review and approve") { onOpenTimesheets() })
                add(MoreEntry("Documents", "Records and expiry") { onOpenDocuments() })
                add(MoreEntry("Onboarding", "New-hire checklists and steps") { onOpenOnboarding() })
            }
        }
        val settings = buildList {
            if (canManage) {
                add(MoreEntry("Settings", "Company, appearance, keys and connections") { onOpenSettings() })
            }
            if (state.isAdmin) {
                add(MoreEntry("Organization settings", "Company name, legal details, country and currency") { onOpenOrganization() })
                add(MoreEntry("Hiring (web)", "Job postings and candidates") { openWeb("hiring") })
                add(MoreEntry("Cases (web)", "Employee cases and discipline") { openWeb("cases") })
                add(MoreEntry("Policies (web)", "Company policies") { openWeb("policies") })
                add(MoreEntry("Growth (web)", "Goals and reviews") { openWeb("growth") })
                add(MoreEntry("Learning (web)", "Courses and training") { openWeb("learning") })
                add(MoreEntry("Settlement (web)", "Final pay and settlements") { openWeb("settlement") })
                add(MoreEntry("Statements (web)", "Financial statements") { openWeb("statements") })
                add(MoreEntry("Payments (web)", "Payment runs") { openWeb("payments") })
                add(MoreEntry("Access admin (web)", "Roles and permissions") { openWeb("access") })
                add(MoreEntry("Rules (web)", "Business rules") { openWeb("rules") })
                add(MoreEntry("Workflows (web)", "Approval workflows") { openWeb("workflows") })
                add(MoreEntry("Packs (web)", "Template packs") { openWeb("packs") })
                add(MoreEntry("Agents (web)", "AI agents") { openWeb("agents") })
                add(MoreEntry("Import (web)", "Data import") { openWeb("settings/import") })
                add(MoreEntry("SSO (web)", "Single sign-on") { openWeb("settings/sso") })
                add(MoreEntry("Restore (web)", "Restore data") { openWeb("restore") })
            }
            add(MoreEntry("Create organization", "A new separate company owned by you") { onOpenNewOrg() })
        }
        MoreScreen(onBack = { showMore = false }, people = people, money = money, ops = ops, settings = settings)
        return
    }

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        bottomBar = {
            if (!hideBottomBar) {
            Column {
                HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant.copy(alpha = 0.6f))
                run {
                    NavigationBar(
                        containerColor = MaterialTheme.colorScheme.surface,
                        tonalElevation = 0.dp,
                    ) {
                        Tab.entries.forEachIndexed { index, t ->
                            val selected = tab == index
                            NavigationBarItem(
                                selected = selected,
                                onClick = {
                                    if (tab != index) {
                                        tab = index
                                        if (t == Tab.WAITING) vm.refresh()
                                    }
                                },
                                icon = {
                                    val waitingCount = state.waiting.size
                                    val showBadge = t == Tab.WAITING && waitingCount > 0
                                    if (showBadge) {
                                        BadgedBox(badge = {
                                            Badge(
                                                containerColor = MaterialTheme.colorScheme.primary,
                                                contentColor = MaterialTheme.colorScheme.onPrimary,
                                            ) { Text(if (waitingCount > 99) "99+" else waitingCount.toString()) }
                                        }) {
                                            Icon(if (selected) t.selectedIcon else t.icon, contentDescription = t.label)
                                        }
                                    } else {
                                        Icon(if (selected) t.selectedIcon else t.icon, contentDescription = t.label)
                                    }
                                },
                                label = { Text(t.label, style = MaterialTheme.typography.labelMedium) },
                                colors = NavigationBarItemDefaults.colors(
                                    selectedIconColor = MaterialTheme.colorScheme.onPrimaryContainer,
                                    selectedTextColor = MaterialTheme.colorScheme.onSurface,
                                    indicatorColor = MaterialTheme.colorScheme.primaryContainer,
                                    unselectedIconColor = MaterialTheme.colorScheme.onSurfaceVariant,
                                    unselectedTextColor = MaterialTheme.colorScheme.onSurfaceVariant,
                                ),
                            )
                        }
                    }
                }
            }
            }
        },
    ) { inner ->
        val contentModifier = Modifier.fillMaxSize().padding(inner)
        when (Tab.entries[tab]) {
            Tab.CHAT -> ChatTabScreen(app = app, modifier = contentModifier)
            Tab.HOME -> TodayScreen(
                state = state,
                modifier = contentModifier,
                onRefresh = { vm.refresh() },
                onOpenChat = { onOpenChat(null) },
                onClockIn = { vm.clockIn() },
                onClockOut = { vm.clockOut() },
                onSeeWaiting = { tab = Tab.WAITING.ordinal },
                onOpenLeave = onOpenLeave,
                onSeePay = { showPay = true },
                onDismissMessage = { vm.clearMessage() },
            )
            Tab.WAITING -> WaitingScreen(
                app = app,
                vm = vm,
                state = state,
                modifier = contentModifier,
                onOpenChat = onOpenChat,
            )
            Tab.ME -> MeScreen(
                app = app,
                vm = vm,
                state = state,
                modifier = contentModifier,
                onOpenMore = { showMore = true },
                onOpenNewOrg = onOpenNewOrg,
            )
        }
    }
}

