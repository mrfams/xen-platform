package com.flow.mobile.ui

import androidx.compose.animation.Crossfade
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.SessionState
import com.flow.mobile.ui.auth.LoginScreen
import com.flow.mobile.ui.auth.SignupScreen
import com.flow.mobile.ui.chat.ChatConversationScreen
import com.flow.mobile.ui.chat.ChatListScreen
import com.flow.mobile.ui.main.MainShell
import com.flow.mobile.ui.screens.LeaveScreen
import com.flow.mobile.ui.screens.BillsScreen
import com.flow.mobile.ui.screens.EmployeesScreen
import com.flow.mobile.ui.screens.InvoicesScreen
import com.flow.mobile.ui.screens.InvoiceCreateScreen
import com.flow.mobile.ui.screens.BillCreateScreen
import com.flow.mobile.ui.screens.PayRunsScreen
import com.flow.mobile.ui.screens.ExpensesScreen
import com.flow.mobile.ui.screens.LeaveTeamScreen
import com.flow.mobile.ui.screens.TimesheetsScreen
import com.flow.mobile.ui.screens.VatScreen
import com.flow.mobile.ui.screens.PeriodsScreen
import com.flow.mobile.ui.screens.BankAccountsScreen
import com.flow.mobile.ui.screens.UnmatchedLinesScreen
import com.flow.mobile.ui.screens.DocumentsScreen
import com.flow.mobile.ui.screens.OnboardingScreen
import com.flow.mobile.ui.screens.SettingsScreen
import com.flow.mobile.ui.screens.AgingScreen
import com.flow.mobile.ui.screens.TaxProfileScreen
import com.flow.mobile.ui.screens.JournalsScreen
import com.flow.mobile.ui.screens.ReportsScreen
import com.flow.mobile.ui.screens.EmployeeCreateScreen
import com.flow.mobile.ui.screens.EmployeeDetailScreen
import com.flow.mobile.ui.screens.MembersScreen
import com.flow.mobile.ui.screens.OrgSetupScreen
import com.flow.mobile.ui.screens.OrgStructureScreen
import com.flow.mobile.ui.screens.OrganizationScreen
import com.flow.mobile.ui.screens.PayslipDetailScreen
import com.flow.mobile.ui.screens.TimesheetDetailScreen

@Composable
fun FlowRoot(app: AppContainer) {
    val state by app.sessionState.collectAsState()
    Crossfade(targetState = state is SessionState.SignedIn, animationSpec = tween(260), label = "session") { signedIn ->
        if (!signedIn) {
            var showSignup by rememberSaveable { mutableStateOf(false) }
            if (showSignup) {
                SignupScreen(app, onBack = { showSignup = false })
            } else {
                LoginScreen(app, onCreateAccount = { showSignup = true })
            }
        } else {
            val me = (state as? SessionState.SignedIn)?.me
            when {
                me == null -> {
                    // Token restored from storage, profile not loaded yet.
                    LaunchedEffect(Unit) {
                        try {
                            app.signedIn(app.repository.me())
                        } catch (_: Exception) {
                            app.signedOut()
                        }
                    }
                    Box(
                        modifier = Modifier.fillMaxSize(),
                        contentAlignment = Alignment.Center,
                    ) {
                        CircularProgressIndicator(color = MaterialTheme.colorScheme.primary)
                    }
                }
                me.tenant_id.isBlank() -> {
                    // Signed in, but no company yet: finish setup before the app shell.
                    OrgSetupScreen(app, onboarding = true)
                }
                else -> {
                    Surface(color = MaterialTheme.colorScheme.background, modifier = Modifier.fillMaxSize()) {
                        key(me.tenant_id) { SignedInNav(app) }
                    }
                }
            }
        }
    }
}

@Composable
private fun SignedInNav(app: AppContainer) {
    val nav = rememberNavController()
    NavHost(navController = nav, startDestination = "main") {
        composable("main") {
            MainShell(
                app = app,
                onOpenChat = { id -> nav.navigate(if (id != null) "chat/" + android.net.Uri.encode(id) else "chat") },
                onOpenLeave = { nav.navigate("leave") },
                onOpenPayslip = { lineId -> nav.navigate("payslip/$lineId") },
                onOpenTimesheet = { id -> nav.navigate("timesheet/$id") },
                onOpenMembers = { nav.navigate("members") },
                onOpenEmployees = { nav.navigate("employees") },
                onOpenStructure = { nav.navigate("structure") },
                onOpenInvoices = { nav.navigate("invoices") },
                onOpenBills = { nav.navigate("bills") },
                onOpenJournals = { nav.navigate("journals") },
                onOpenReports = { nav.navigate("reports") },
                onOpenPayRuns = { nav.navigate("payruns") },
                onOpenExpenses = { nav.navigate("expenses") },
                onOpenLeaveTeam = { nav.navigate("leaveteam") },
                onOpenTimesheets = { nav.navigate("timesheets") },
                onOpenVat = { nav.navigate("vat") },
                onOpenPeriods = { nav.navigate("periods") },
                onOpenBankAccounts = { nav.navigate("bankaccounts") },
                onOpenUnmatched = { nav.navigate("unmatched") },
                onOpenDocuments = { nav.navigate("documents") },
                onOpenOnboarding = { nav.navigate("onboarding") },
                onOpenSettings = { nav.navigate("settings") },
                onOpenAging = { nav.navigate("aging") },
                onOpenOrganization = { nav.navigate("organization") },
                onOpenNewOrg = { nav.navigate("new-org") },
            )
        }
        composable("leave") {
            LeaveScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("members") {
            MembersScreen(
                app = app,
                myUserId = app.session.userId,
                onBack = { nav.popBackStack() },
            )
        }
        composable("employees") {
            EmployeesScreen(
                app = app,
                onBack = { nav.popBackStack() },
                onOpenEmployee = { id -> nav.navigate("employees/$id") },
                onCreate = { nav.navigate("employees/new") },
                onOpenMembers = { nav.navigate("members") },
            )
        }
        composable("employees/new") {
            EmployeeCreateScreen(
                app = app,
                onBack = { nav.popBackStack() },
                onCreated = { id -> nav.navigate("employees/$id") { popUpTo("employees") } },
            )
        }
        composable("employees/{id}") { entry ->
            val eid = entry.arguments?.getString("id") ?: ""
            EmployeeDetailScreen(
                app = app,
                employeeId = eid,
                onBack = { nav.popBackStack() },
                onOpenTaxProfile = { nav.navigate("employees/$eid/tax-profile") },
            )
        }
        composable("employees/{id}/tax-profile") { entry ->
            TaxProfileScreen(
                app = app,
                employeeId = entry.arguments?.getString("id") ?: "",
                onBack = { nav.popBackStack() },
            )
        }
        composable("structure") {
            OrgStructureScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("invoices") {
            InvoicesScreen(app = app, onBack = { nav.popBackStack() }, onNew = { nav.navigate("invoices/new") })
        }
        composable("invoices/new") {
            InvoiceCreateScreen(app = app, onBack = { nav.popBackStack() }, onCreated = { })
        }
        composable("bills") {
            BillsScreen(app = app, onBack = { nav.popBackStack() }, onNew = { nav.navigate("bills/new") })
        }
        composable("bills/new") {
            BillCreateScreen(app = app, onBack = { nav.popBackStack() }, onCreated = { })
        }
        composable("journals") {
            JournalsScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("reports") {
            ReportsScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("payruns") {
            PayRunsScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("expenses") {
            ExpensesScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("leaveteam") {
            LeaveTeamScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("timesheets") {
            TimesheetsScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("vat") {
            VatScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("periods") {
            PeriodsScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("bankaccounts") {
            BankAccountsScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("unmatched") {
            UnmatchedLinesScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("documents") {
            DocumentsScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("onboarding") {
            OnboardingScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("settings") {
            SettingsScreen(
                app = app,
                onBack = { nav.popBackStack() },
                onOpenOrganization = { nav.navigate("organization") },
            )
        }
        composable("aging") {
            AgingScreen(app = app, onBack = { nav.popBackStack() })
        }
        composable("organization") {
            OrganizationScreen(
                app = app,
                onBack = { nav.popBackStack() },
                onSaved = { app.refreshSessionState() },
            )
        }
        composable("new-org") {
            OrgSetupScreen(
                app = app,
                onboarding = false,
                onBack = { nav.popBackStack() },
                onDone = { nav.popBackStack() },
            )
        }
        composable("chat") {
            ChatListScreen(
                app = app,
                onBack = { nav.popBackStack() },
                onOpenChat = { id -> nav.navigate("chat/$id") },
            )
        }
        composable("chat/{id}") { entry ->
            ChatConversationScreen(
                app = app,
                chatId = entry.arguments?.getString("id") ?: "",
                onBack = { nav.popBackStack() },
            )
        }
        composable("payslip/{id}") { entry ->
            PayslipDetailScreen(
                app = app,
                payslipId = entry.arguments?.getString("id") ?: "",
                onBack = { nav.popBackStack() },
            )
        }
        composable("timesheet/{id}") { entry ->
            TimesheetDetailScreen(
                app = app,
                timesheetId = entry.arguments?.getString("id") ?: "",
                onBack = { nav.popBackStack() },
            )
        }
    }
}
