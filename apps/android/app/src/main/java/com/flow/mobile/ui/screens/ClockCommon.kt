package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Login
import androidx.compose.material.icons.rounded.Logout
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.flow.mobile.data.Punch
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.StatusPill
import com.flow.mobile.ui.main.MainUiState
import kotlinx.coroutines.delay
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

/** The open punch from today's list, if the server says we are on the clock. */
fun openPunchToday(state: MainUiState): Punch? {
    val today = LocalDate.now().toString()
    return state.punches
        .filter { Formats.parseInstant(it.punch_in)?.atZone(ZoneId.systemDefault())?.toLocalDate()?.toString() == today }
        .lastOrNull { it.punch_out.isBlank() }
}

fun clockedInSince(state: MainUiState): Instant? {
    state.queue.pendingIn?.let { p -> Formats.parseInstant(p.at)?.let { return it } }
    openPunchToday(state)?.let { p -> return Formats.parseInstant(p.punch_in) }
    return null
}

fun todayPunches(state: MainUiState): List<Punch> {
    val today = LocalDate.now().toString()
    return state.punches.filter {
        Formats.parseInstant(it.punch_in)?.atZone(ZoneId.systemDefault())?.toLocalDate()?.toString() == today
    }
}

@Composable
fun LiveElapsed(startMillis: Long): String {
    var now by remember { mutableLongStateOf(System.currentTimeMillis()) }
    LaunchedEffect(startMillis) {
        while (true) {
            now = System.currentTimeMillis()
            delay(1000)
        }
    }
    val elapsed = ((now - startMillis) / 1000).coerceAtLeast(0)
    val h = elapsed / 3600
    val m = (elapsed % 3600) / 60
    val s = elapsed % 60
    return "%02d:%02d:%02d".format(h, m, s)
}

@Composable
fun ClockCard(
    state: MainUiState,
    onClockIn: () -> Unit,
    onClockOut: () -> Unit,
    modifier: Modifier = Modifier,
    showEmployeeHint: Boolean = true,
) {
    val onClockSince = clockedInSince(state)
    val isIn = onClockSince != null
    val pending = state.queue.pendingIn != null
    val darkCard = Color(0xFF0C0E17)
    val inkText = Color(0xFFF7F6F2)
    val hintText = Color(0xFFAEB4C6)

    if (state.selfLoaded && state.employee?.id.isNullOrBlank() && showEmployeeHint) {
        Column(
            modifier = modifier
                .fillMaxWidth()
                .clip(MaterialTheme.shapes.large)
                .background(MaterialTheme.colorScheme.surface)
                .border(1.dp, MaterialTheme.colorScheme.outlineVariant, MaterialTheme.shapes.large)
                .padding(20.dp),
        ) {
            Text("Your login is not linked to a staff record yet", style = MaterialTheme.typography.titleMedium)
            Spacer(Modifier.height(6.dp))
            Text(
                "Clock-in, leave and payslips need an employee record linked to your login. Ask your HR admin to link it in Flow.",
                style = MaterialTheme.typography.bodyMedium,
                color = MaterialTheme.colorScheme.onSurfaceVariant,
            )
        }
        return
    }

    Column(
        modifier = modifier
            .fillMaxWidth()
            .clip(MaterialTheme.shapes.large)
            .background(darkCard)
            .padding(20.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    if (isIn) "ON THE CLOCK" else "NOT CLOCKED IN",
                    style = MaterialTheme.typography.labelSmall,
                    color = if (isIn) Color(0xFFD9F36A) else hintText,
                    letterSpacing = 1.2.sp,
                )
                Spacer(Modifier.height(6.dp))
                if (isIn && onClockSince != null) {
                    LiveElapsedText(onClockSince.toEpochMilli())
                } else {
                    Text(
                        "Ready when you are",
                        style = MaterialTheme.typography.headlineMedium,
                        color = inkText,
                    )
                }
            }
            if (isIn) StatusPill(text = if (pending) "Waiting to sync" else "Clocked in", tone = if (pending) com.flow.mobile.ui.PillTone.Warn else com.flow.mobile.ui.PillTone.Lime)
        }
        Spacer(Modifier.height(8.dp))
        Text(
            when {
                pending && onClockSince != null -> "Saved on this phone at ${Formats.time(onClockSince)}. It will sync when you are online."
                isIn && onClockSince != null -> "Clocked in at ${Formats.time(onClockSince)}"
                else -> "Clock in when your shift starts. Your hours go to your timesheet."
            },
            style = MaterialTheme.typography.bodyMedium,
            color = hintText,
        )
        Spacer(Modifier.height(18.dp))
        val busy = state.clockBusy
        Button(
            onClick = { if (isIn) onClockOut() else onClockIn() },
            enabled = !busy,
            modifier = Modifier.fillMaxWidth().height(52.dp),
            shape = MaterialTheme.shapes.medium,
            colors = ButtonDefaults.buttonColors(
                containerColor = if (isIn) Color(0xFF2A2E42) else Color(0xFFD9F36A),
                contentColor = if (isIn) inkText else Color(0xFF1A2100),
                disabledContainerColor = if (isIn) Color(0xFF2A2E42).copy(alpha = 0.6f) else Color(0xFFD9F36A).copy(alpha = 0.5f),
                disabledContentColor = if (isIn) inkText.copy(alpha = 0.7f) else Color(0xFF1A2100).copy(alpha = 0.7f),
            ),
        ) {
            if (busy) {
                CircularProgressIndicator(
                    modifier = Modifier.size(20.dp),
                    strokeWidth = 2.dp,
                    color = if (isIn) inkText else Color(0xFF1A2100),
                )
            } else {
                Icon(
                    if (isIn) Icons.Rounded.Logout else Icons.Rounded.Login,
                    contentDescription = null,
                    modifier = Modifier.size(19.dp),
                )
                Spacer(Modifier.width(8.dp))
                Text(
                    if (isIn) "Clock out" else "Clock in",
                    style = MaterialTheme.typography.labelLarge,
                    fontWeight = FontWeight.SemiBold,
                )
            }
        }
    }
}

@Composable
private fun LiveElapsedText(startMillis: Long) {
    val elapsed = LiveElapsed(startMillis)
    Text(
        elapsed,
        style = MaterialTheme.typography.headlineLarge.copy(
            fontFamily = FontFamily.SansSerif,
            fontWeight = FontWeight.SemiBold,
            fontSize = 38.sp,
            letterSpacing = 0.5.sp,
        ),
        color = Color(0xFFF7F6F2),
    )
}

fun statusTone(status: String): com.flow.mobile.ui.PillTone = when (status.lowercase()) {
    "approved", "active", "posted", "paid", "present", "ok", "completed" -> com.flow.mobile.ui.PillTone.Good
    "pending", "draft", "submitted", "calculated", "probation", "open", "partially_paid" -> com.flow.mobile.ui.PillTone.Warn
    "rejected", "terminated", "void", "failed", "overdue", "suspended" -> com.flow.mobile.ui.PillTone.Bad
    else -> com.flow.mobile.ui.PillTone.Neutral
}

fun leaveKindLabel(kind: String): String = when (kind.lowercase()) {
    "pto" -> "PTO"
    "annual" -> "Annual leave"
    "sick" -> "Sick leave"
    "unpaid" -> "Unpaid leave"
    "maternity" -> "Maternity leave"
    "paternity" -> "Paternity leave"
    else -> Formats.titleCase(kind).ifBlank { "Leave" }
}

fun statusLabel(status: String): String = when (status.lowercase()) {
    "pto" -> "PTO"
    else -> Formats.titleCase(status).ifBlank { "—" }
}
