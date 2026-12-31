package com.flow.mobile.ui.main

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.Payments
import androidx.compose.material.icons.outlined.Person
import androidx.compose.material.icons.outlined.Schedule
import androidx.compose.material.icons.outlined.WbSunny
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
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import com.flow.mobile.data.AppContainer
import com.flow.mobile.ui.screens.MeScreen
import com.flow.mobile.ui.screens.PayScreen
import com.flow.mobile.ui.screens.TimeScreen
import com.flow.mobile.ui.screens.TodayScreen
import com.flow.mobile.ui.screens.WaitingScreen

private enum class Tab(val label: String, val icon: ImageVector, val selectedIcon: ImageVector) {
    TODAY("Today", Icons.Outlined.WbSunny, Icons.Rounded.WbSunny),
    WAITING("Waiting", Icons.Outlined.Notifications, Icons.Rounded.Notifications),
    TIME("Time", Icons.Outlined.Schedule, Icons.Rounded.Schedule),
    PAY("Pay", Icons.Outlined.Payments, Icons.Rounded.Payments),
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
    val lifecycleOwner = LocalLifecycleOwner.current

    DisposableEffect(lifecycleOwner) {
        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME) {
                vm.refresh()
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        contentWindowInsets = WindowInsets(0, 0, 0, 0),
        bottomBar = {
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
                                        if (t == Tab.TIME || t == Tab.WAITING) vm.refresh()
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
        },
    ) { inner ->
        val contentModifier = Modifier.fillMaxSize().padding(inner)
        when (Tab.entries[tab]) {
            Tab.TODAY -> TodayScreen(
                state = state,
                modifier = contentModifier,
                onRefresh = { vm.refresh() },
                onOpenChat = { onOpenChat(null) },
                onClockIn = { vm.clockIn() },
                onClockOut = { vm.clockOut() },
                onSeeWaiting = { tab = Tab.WAITING.ordinal },
                onOpenLeave = onOpenLeave,
                onSeePay = { tab = Tab.PAY.ordinal },
                onDismissMessage = { vm.clearMessage() },
            )
            Tab.WAITING -> WaitingScreen(
                app = app,
                vm = vm,
                state = state,
                modifier = contentModifier,
                onOpenChat = onOpenChat,
            )
            Tab.TIME -> TimeScreen(
                state = state,
                modifier = contentModifier,
                onRefresh = { vm.refresh() },
                onClockIn = { vm.clockIn() },
                onClockOut = { vm.clockOut() },
                onOpenTimesheet = onOpenTimesheet,
                onDismissMessage = { vm.clearMessage() },
            )
            Tab.PAY -> PayScreen(
                state = state,
                modifier = contentModifier,
                onRefresh = { vm.refresh() },
                onOpenPayslip = onOpenPayslip,
            )
            Tab.ME -> MeScreen(
                app = app,
                vm = vm,
                state = state,
                modifier = contentModifier,
                onOpenMembers = onOpenMembers,
                onOpenEmployees = onOpenEmployees,
                onOpenStructure = onOpenStructure,
                onOpenInvoices = onOpenInvoices,
                onOpenBills = onOpenBills,
                onOpenJournals = onOpenJournals,
                onOpenReports = onOpenReports,
                onOpenPayRuns = onOpenPayRuns,
                onOpenExpenses = onOpenExpenses,
                onOpenLeaveTeam = onOpenLeaveTeam,
                onOpenTimesheets = onOpenTimesheets,
                onOpenVat = onOpenVat,
                onOpenPeriods = onOpenPeriods,
                onOpenBankAccounts = onOpenBankAccounts,
                onOpenUnmatched = onOpenUnmatched,
                onOpenDocuments = onOpenDocuments,
                onOpenOnboarding = onOpenOnboarding,
                onOpenSettings = onOpenSettings,
                onOpenAging = onOpenAging,
                onOpenOrganization = onOpenOrganization,
                onOpenNewOrg = onOpenNewOrg,
            )
        }
    }
}

