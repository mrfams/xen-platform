package com.flow.mobile.ui.screens

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateColorAsState
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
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
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.flow.mobile.data.Punch
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.StatusPill
import com.flow.mobile.ui.main.MainUiState
import com.flow.mobile.ui.theme.FlowLime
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

    // Motion: a slow glow while on the clock, a shine sweep while off,
    // and a spring press on the button.
    val motion = rememberInfiniteTransition(label = "clock motion")
    val glow by motion.animateFloat(
        initialValue = 0.25f,
        targetValue = 1f,
        animationSpec = infiniteRepeatable(tween(2200, easing = FastOutSlowInEasing), RepeatMode.Reverse),
        label = "glow",
    )
    val sweep by motion.animateFloat(
        initialValue = 0f,
        targetValue = 1f,
        animationSpec = infiniteRepeatable(tween(2800, easing = LinearEasing), RepeatMode.Restart),
        label = "shine",
    )
    val borderColor by animateColorAsState(
        targetValue = if (isIn) FlowLime.copy(alpha = 0.42f) else Color.White.copy(alpha = 0.08f),
        animationSpec = tween(450),
        label = "card border",
    )
    val press = remember { MutableInteractionSource() }
    val pressed by press.collectIsPressedAsState()
    val pressScale by animateFloatAsState(
        targetValue = if (pressed) 0.965f else 1f,
        animationSpec = spring(dampingRatio = 0.5f, stiffness = 700f),
        label = "button press",
    )
    val haptic = LocalHapticFeedback.current
    val ring = remember { Animatable(0f) }
    LaunchedEffect(isIn) {
        if (isIn) {
            ring.snapTo(0f)
            ring.animateTo(1f, tween(800, easing = FastOutSlowInEasing))
            ring.snapTo(0f)
        }
    }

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

    val shape = MaterialTheme.shapes.large
    Column(
        modifier = modifier
            .fillMaxWidth()
            .clip(shape)
            .background(darkCard)
            .border(1.dp, borderColor, shape),
    ) {
        Box(modifier = Modifier.fillMaxWidth()) {
            // Animated glow and shine painted behind the content.
            Box(
                modifier = Modifier.matchParentSize().drawBehind {
                    if (isIn) {
                        val radius = size.maxDimension * 0.95f
                        drawRect(
                            Brush.radialGradient(
                                colors = listOf(FlowLime.copy(alpha = 0.16f * glow), Color.Transparent),
                                center = Offset(size.width * 0.82f, size.height * 0.18f),
                                radius = radius,
                            ),
                        )
                    } else {
                        val travel = size.width * 2.2f
                        val x = -size.width + sweep * travel
                        drawRect(
                            Brush.linearGradient(
                                colors = listOf(Color.Transparent, FlowLime.copy(alpha = 0.09f), Color.Transparent),
                                start = Offset(x - size.width * 0.5f, 0f),
                                end = Offset(x + size.width * 0.5f, size.height),
                            ),
                        )
                    }
                },
            )
            Column(modifier = Modifier.padding(20.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Column(modifier = Modifier.weight(1f)) {
                        AnimatedContent(
                            targetState = isIn,
                            transitionSpec = {
                                (fadeIn(tween(240)) + slideInVertically { it / 2 }) togetherWith
                                    (fadeOut(tween(120)) + slideOutVertically { -it / 2 })
                            },
                            label = "clock state",
                        ) { on ->
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                if (on) {
                                    Box(
                                        modifier = Modifier
                                            .size((7 + 2 * glow).dp)
                                            .background(FlowLime.copy(alpha = 0.45f + 0.55f * glow), RoundedCornerShape(999.dp)),
                                    )
                                    Spacer(Modifier.width(7.dp))
                                }
                                Text(
                                    if (on) "ON THE CLOCK" else "NOT CLOCKED IN",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = if (on) FlowLime else hintText,
                                    letterSpacing = 1.2.sp,
                                )
                            }
                        }
                        Spacer(Modifier.height(6.dp))
                        AnimatedContent(
                            targetState = if (isIn && onClockSince != null) "live" else "ready",
                            transitionSpec = { (fadeIn(tween(260)) + scaleIn(initialScale = 0.96f)) togetherWith fadeOut(tween(140)) },
                            label = "clock headline",
                        ) { kind ->
                            if (kind == "live" && onClockSince != null) {
                                LiveElapsedText(onClockSince.toEpochMilli())
                            } else {
                                Text(
                                    "Ready when you are",
                                    style = MaterialTheme.typography.headlineMedium,
                                    color = inkText,
                                )
                            }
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
                val buttonBg by animateColorAsState(
                    targetValue = if (isIn) Color(0xFF2A2E42) else FlowLime,
                    animationSpec = tween(380),
                    label = "button colour",
                )
                val buttonFg by animateColorAsState(
                    targetValue = if (isIn) inkText else Color(0xFF1A2100),
                    animationSpec = tween(380),
                    label = "button text colour",
                )
                Button(
                    onClick = {
                        haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                        if (isIn) onClockOut() else onClockIn()
                    },
                    enabled = !busy,
                    interactionSource = press,
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(54.dp)
                        .graphicsLayer {
                            scaleX = pressScale
                            scaleY = pressScale
                        },
                    shape = MaterialTheme.shapes.medium,
                    colors = ButtonDefaults.buttonColors(
                        containerColor = buttonBg,
                        contentColor = buttonFg,
                        disabledContainerColor = buttonBg.copy(alpha = 0.55f),
                        disabledContentColor = buttonFg.copy(alpha = 0.7f),
                    ),
                ) {
                    if (busy) {
                        CircularProgressIndicator(
                            modifier = Modifier.size(20.dp),
                            strokeWidth = 2.dp,
                            color = buttonFg,
                        )
                    } else {
                        AnimatedContent(
                            targetState = isIn,
                            transitionSpec = {
                                (fadeIn(tween(200)) + scaleIn(initialScale = 0.7f)) togetherWith
                                    (fadeOut(tween(120)) + scaleOut(targetScale = 0.7f))
                            },
                            label = "button label",
                        ) { on ->
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Icon(
                                    if (on) Icons.Rounded.Logout else Icons.Rounded.Login,
                                    contentDescription = null,
                                    modifier = Modifier.size(19.dp),
                                )
                                Spacer(Modifier.width(8.dp))
                                Text(
                                    if (on) "Clock out" else "Clock in",
                                    style = MaterialTheme.typography.labelLarge,
                                    fontWeight = FontWeight.SemiBold,
                                )
                            }
                        }
                    }
                }
            }
            // A single expanding ring when the card switches to on the clock.
            val ringValue = ring.value
            if (ringValue > 0.001f) {
                Box(
                    modifier = Modifier
                        .matchParentSize()
                        .graphicsLayer {
                            scaleX = 0.92f + ringValue * 0.18f
                            scaleY = 0.92f + ringValue * 0.18f
                            alpha = 1f - ringValue
                        }
                        .border(2.dp, FlowLime.copy(alpha = 0.8f), shape),
                )
            }
        }
    }
}

@Composable
private fun LiveElapsedText(startMillis: Long) {
    val elapsed = LiveElapsed(startMillis)
    AnimatedContent(
        targetState = elapsed,
        transitionSpec = {
            (fadeIn(tween(160)) + slideInVertically { it / 2 }) togetherWith
                (fadeOut(tween(90)) + slideOutVertically { -it / 2 })
        },
        label = "elapsed time",
    ) { text ->
        Text(
            text,
            style = MaterialTheme.typography.headlineLarge.copy(
                fontFamily = FontFamily.SansSerif,
                fontWeight = FontWeight.SemiBold,
                fontSize = 38.sp,
                letterSpacing = 0.5.sp,
            ),
            color = Color(0xFFF7F6F2),
        )
    }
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
