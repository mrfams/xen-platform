package com.flow.mobile.ui

import androidx.compose.animation.Crossfade
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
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
            Surface(color = MaterialTheme.colorScheme.background, modifier = Modifier.fillMaxSize()) {
                SignedInNav(app)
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
            )
        }
        composable("leave") {
            LeaveScreen(app = app, onBack = { nav.popBackStack() })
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
