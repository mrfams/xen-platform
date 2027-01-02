package com.xeem.mobile.ui.auth

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Dns
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material.icons.rounded.Visibility
import androidx.compose.material.icons.rounded.VisibilityOff
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemButton
import com.xeem.mobile.ui.XeemTextField
import com.xeem.mobile.ui.theme.XeemLime
import kotlinx.coroutines.launch

@Composable
fun LoginScreen(app: AppContainer, onCreateAccount: () -> Unit = {}) {
    val scope = rememberCoroutineScope()
    val focus = LocalFocusManager.current
    var email by rememberSaveable { mutableStateOf("") }
    var password by rememberSaveable { mutableStateOf("") }
    var showPassword by rememberSaveable { mutableStateOf(false) }
    var loading by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var mfaChallenge by rememberSaveable { mutableStateOf("") }
    var mfaCode by rememberSaveable { mutableStateOf("") }
    var serverDialog by remember { mutableStateOf(false) }
    var serverUrl by remember { mutableStateOf(app.session.serverUrl) }
    var forgotOpen by remember { mutableStateOf(false) }
    var forgotEmail by remember { mutableStateOf("") }
    var forgotSent by remember { mutableStateOf(false) }
    var forgotError by remember { mutableStateOf("") }

    fun finishSignIn() {
        scope.launch {
            try {
                val me = app.repository.me()
                app.signedIn(me)
            } catch (e: ApiException) {
                if (e.isAuth) {
                    error = "Signed in, but the session could not be saved. Try again."
                } else {
                    app.signedIn(app.repository.cachedMe())
                }
            }
        }
    }

    fun submit() {
        if (loading) return
        error = ""
        if (mfaChallenge.isNotBlank()) {
            if (mfaCode.trim().length < 6) { error = "Enter the 6-digit code from your authenticator app."; return }
            loading = true
            scope.launch {
                try {
                    app.repository.verifyMfa(mfaChallenge, mfaCode)
                    finishSignIn()
                } catch (e: ApiException) {
                    error = e.message
                } finally { loading = false }
            }
            return
        }
        if (email.isBlank() || !email.contains("@")) { error = "Enter your work email."; return }
        if (password.isBlank()) { error = "Enter your password."; return }
        focus.clearFocus()
        loading = true
        scope.launch {
            try {
                val out = app.repository.login(email, password)
                if (out.mfa_required) {
                    mfaChallenge = out.mfa_challenge
                    mfaCode = ""
                    error = ""
                } else {
                    finishSignIn()
                }
            } catch (e: ApiException) {
                error = e.message
            } catch (e: Exception) {
                error = "Something went wrong. Try again."
            } finally { loading = false }
        }
    }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background),
    ) {
        // Soft brand wash behind the header.
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .height(300.dp)
                .background(
                    Brush.verticalGradient(
                        listOf(
                            MaterialTheme.colorScheme.primary.copy(alpha = 0.14f),
                            Color.Transparent,
                        ),
                    ),
                ),
        )
        Column(
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                .navigationBarsPadding()
                .imePadding()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 24.dp),
        ) {
            Spacer(Modifier.height(36.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(
                    modifier = Modifier
                        .size(46.dp)
                        .background(MaterialTheme.colorScheme.primary, RoundedCornerShape(14.dp)),
                    contentAlignment = Alignment.Center,
                ) {
                    Text("F", color = Color.White, fontWeight = FontWeight.Bold, fontSize = 24.sp)
                    Box(
                        modifier = Modifier
                            .align(Alignment.BottomEnd)
                            .padding(8.dp)
                            .size(8.dp)
                            .background(XeemLime, RoundedCornerShape(999.dp)),
                    )
                }
                Spacer(Modifier.width(12.dp))
                Text(
                    "Xeem",
                    style = MaterialTheme.typography.titleLarge,
                    color = MaterialTheme.colorScheme.onBackground,
                    fontWeight = FontWeight.SemiBold,
                )
            }

            Spacer(Modifier.height(44.dp))
            Text(
                if (mfaChallenge.isBlank()) "Welcome back." else "One more step.",
                style = MaterialTheme.typography.displaySmall,
                color = MaterialTheme.colorScheme.onBackground,
            )
            Spacer(Modifier.height(10.dp))
            Text(
                if (mfaChallenge.isBlank())
                    "Sign in to your workspace for pay, time, leave and approvals."
                else
                    "Enter the 6-digit code from your authenticator app for ${email.trim()}.",
                style = MaterialTheme.typography.bodyLarge,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )

            Spacer(Modifier.height(28.dp))
            if (error.isNotBlank()) {
                ErrorBanner(error)
                Spacer(Modifier.height(14.dp))
            }

            if (mfaChallenge.isBlank()) {
                XeemTextField(
                    value = email,
                    onValueChange = { email = it; error = "" },
                    label = "Work email",
                    placeholder = "name@company.com",
                    enabled = !loading,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email, imeAction = ImeAction.Next),
                    modifier = Modifier.fillMaxWidth(),
                )
                Spacer(Modifier.height(14.dp))
                XeemTextField(
                    value = password,
                    onValueChange = { password = it; error = "" },
                    label = "Password",
                    enabled = !loading,
                    visualTransformation = if (showPassword) VisualTransformation.None else PasswordVisualTransformation(),
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
                    keyboardActions = KeyboardActions(onDone = { submit() }),
                    trailingIcon = {
                        IconButton(onClick = { showPassword = !showPassword }) {
                            Icon(
                                if (showPassword) Icons.Rounded.VisibilityOff else Icons.Rounded.Visibility,
                                contentDescription = if (showPassword) "Hide password" else "Show password",
                                tint = MaterialTheme.colorScheme.onSurfaceVariant,
                            )
                        }
                    },
                )
                Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.End) {
                    TextButton(onClick = { forgotOpen = true; forgotEmail = email; forgotSent = false; forgotError = "" }) {
                        Text("Forgot password?", style = MaterialTheme.typography.labelLarge)
                    }
                }
            } else {
                XeemTextField(
                    value = mfaCode,
                    onValueChange = { mfaCode = it.filter { ch -> ch.isDigit() }.take(6); error = "" },
                    label = "6-digit code",
                    placeholder = "000000",
                    enabled = !loading,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword, imeAction = ImeAction.Done),
                    keyboardActions = KeyboardActions(onDone = { submit() }),
                    modifier = Modifier.fillMaxWidth(),
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { mfaChallenge = ""; mfaCode = ""; error = "" }, enabled = !loading) {
                    Text("Use a different account")
                }
            }

            Spacer(Modifier.height(8.dp))
            XeemButton(
                text = when {
                    loading -> "Signing in…"
                    mfaChallenge.isNotBlank() -> "Verify and sign in"
                    else -> "Sign in"
                },
                onClick = { submit() },
                loading = loading,
            )

            if (mfaChallenge.isBlank()) {
                Row(
                    modifier = Modifier.fillMaxWidth().padding(top = 6.dp),
                    horizontalArrangement = Arrangement.Center,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Text(
                        "New to Xeem?",
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    TextButton(onClick = onCreateAccount, enabled = !loading) {
                        Text("Create an account", style = MaterialTheme.typography.labelLarge)
                    }
                }
            }

            Spacer(Modifier.height(18.dp))
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .clickable(enabled = !loading) { serverDialog = true }
                    .padding(vertical = 8.dp),
                horizontalArrangement = Arrangement.Center,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(
                    Icons.Rounded.Dns,
                    contentDescription = null,
                    tint = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.size(15.dp),
                )
                Spacer(Modifier.width(6.dp))
                Text(
                    "Server: ${app.session.serverUrl}",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Spacer(Modifier.height(12.dp))
            Text(
                "Xeem · v${com.xeem.mobile.BuildConfig.VERSION_NAME}",
                style = MaterialTheme.typography.labelSmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.7f),
                modifier = Modifier.align(Alignment.CenterHorizontally),
            )
            Spacer(Modifier.height(20.dp))
        }
    }

    if (serverDialog) {
        AlertDialog(
            onDismissRequest = { serverDialog = false },
            title = { Text("Server address") },
            text = {
                Column {
                    Text(
                        "The Xeem API or your Xeem website address. Use https://your-xeem-site.com for a deployed site, or your computer's address on the same Wi-Fi for local testing.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    Spacer(Modifier.height(12.dp))
                    XeemTextField(
                        value = serverUrl,
                        onValueChange = { serverUrl = it },
                        label = "Server URL",
                        placeholder = "https://xen-flow-api.vercel.app",
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                    )
                }
            },
            confirmButton = {
                TextButton(onClick = {
                    val cleaned = serverUrl.trim().trimEnd('/')
                    if (cleaned.startsWith("http://") || cleaned.startsWith("https://")) {
                        app.session.serverUrl = cleaned
                        serverUrl = app.session.serverUrl
                        error = ""
                        serverDialog = false
                    } else {
                        error = "Server address must start with http:// or https://"
                    }
                }) { Text("Save") }
            },
            dismissButton = {
                TextButton(onClick = { serverDialog = false; serverUrl = app.session.serverUrl }) { Text("Cancel") }
            },
        )
    }

    if (forgotOpen) {
        AlertDialog(
            onDismissRequest = { forgotOpen = false },
            title = { Text("Reset your password") },
            text = {
                Column {
                    if (forgotSent) {
                        Text(
                            "If that email belongs to a Xeem account, a reset link is on its way. Check your inbox.",
                            style = MaterialTheme.typography.bodyMedium,
                        )
                    } else {
                        Text(
                            "Enter your work email. We will send a link to set a new password.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        Spacer(Modifier.height(12.dp))
                        XeemTextField(
                            value = forgotEmail,
                            onValueChange = { forgotEmail = it; forgotError = "" },
                            label = "Work email",
                            placeholder = "name@company.com",
                            error = forgotError.takeIf { it.isNotBlank() },
                            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email),
                        )
                    }
                }
            },
            confirmButton = {
                if (forgotSent) {
                    TextButton(onClick = { forgotOpen = false }) { Text("Close") }
                } else {
                    TextButton(onClick = {
                        if (!forgotEmail.contains("@")) { forgotError = "Enter a valid email."; return@TextButton }
                        scope.launch {
                            try {
                                app.repository.forgotPassword(forgotEmail)
                                forgotSent = true
                            } catch (e: ApiException) {
                                forgotError = e.message
                            }
                        }
                    }) { Text("Send link") }
                }
            },
            dismissButton = {
                if (!forgotSent) TextButton(onClick = { forgotOpen = false }) { Text("Cancel") }
            },
        )
    }
}
