package com.flow.mobile.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

// Flow palette from the public site: warm paper, ink, indigo, lime.
val FlowIndigo = Color(0xFF4F52E3)
val FlowLime = Color(0xFFD9F36A)
val FlowCream = Color(0xFFF6F3EC)
val FlowInk = Color(0xFF0C0E15)

private val LightColors = lightColorScheme(
    primary = Color(0xFF4F52E3),
    onPrimary = Color.White,
    primaryContainer = Color(0xFFE4E5FF),
    onPrimaryContainer = Color(0xFF1B1E7A),
    secondary = Color(0xFFC4E24D),
    onSecondary = Color(0xFF1B2400),
    secondaryContainer = Color(0xFFE9F7B8),
    onSecondaryContainer = Color(0xFF2A3400),
    tertiary = Color(0xFFFFD8C2),
    onTertiary = Color(0xFF4A2410),
    tertiaryContainer = Color(0xFFFFE7D8),
    onTertiaryContainer = Color(0xFF3A1B0B),
    background = Color(0xFFF6F3EC),
    onBackground = Color(0xFF12141C),
    surface = Color(0xFFFFFFFF),
    onSurface = Color(0xFF12141C),
    surfaceVariant = Color(0xFFEFEBE1),
    onSurfaceVariant = Color(0xFF56544A),
    surfaceContainerLowest = Color(0xFFFFFFFF),
    surfaceContainerLow = Color(0xFFFBF9F4),
    surfaceContainer = Color(0xFFF7F4ED),
    surfaceContainerHigh = Color(0xFFF0EDE5),
    surfaceContainerHighest = Color(0xFFEAE6DC),
    outline = Color(0xFF8C897D),
    outlineVariant = Color(0xFFE1DCD0),
    error = Color(0xFFBA1A1A),
    onError = Color.White,
    errorContainer = Color(0xFFFFDAD6),
    onErrorContainer = Color(0xFF410002),
)

private val DarkColors = darkColorScheme(
    primary = Color(0xFFA9ABFF),
    onPrimary = Color(0xFF16185C),
    primaryContainer = Color(0xFF2B2E86),
    onPrimaryContainer = Color(0xFFE1E2FF),
    secondary = Color(0xFFD9F36A),
    onSecondary = Color(0xFF1F2600),
    secondaryContainer = Color(0xFF3B4705),
    onSecondaryContainer = Color(0xFFEAF8B5),
    tertiary = Color(0xFFFFD8C2),
    onTertiary = Color(0xFF42210E),
    tertiaryContainer = Color(0xFF5C3420),
    onTertiaryContainer = Color(0xFFFFDBC8),
    background = Color(0xFF0B0D14),
    onBackground = Color(0xFFECECF2),
    surface = Color(0xFF12151F),
    onSurface = Color(0xFFECECF2),
    surfaceVariant = Color(0xFF1C2030),
    onSurfaceVariant = Color(0xFFB7BAC8),
    surfaceContainerLowest = Color(0xFF0E1119),
    surfaceContainerLow = Color(0xFF10131C),
    surfaceContainer = Color(0xFF161A26),
    surfaceContainerHigh = Color(0xFF1C2130),
    surfaceContainerHighest = Color(0xFF232838),
    outline = Color(0xFF8D92A6),
    outlineVariant = Color(0xFF30364A),
    error = Color(0xFFFFB4AB),
    onError = Color(0xFF690005),
    errorContainer = Color(0xFF93000A),
    onErrorContainer = Color(0xFFFFDAD6),
)

private val FlowTypography = Typography().let { base ->
    val serif = FontFamily.Serif
    base.copy(
        displaySmall = TextStyle(
            fontFamily = serif, fontWeight = FontWeight.Normal, fontSize = 34.sp,
            lineHeight = 40.sp, letterSpacing = (-0.4).sp,
        ),
        headlineLarge = TextStyle(
            fontFamily = serif, fontWeight = FontWeight.Normal, fontSize = 30.sp,
            lineHeight = 36.sp, letterSpacing = (-0.3).sp,
        ),
        headlineMedium = TextStyle(
            fontFamily = serif, fontWeight = FontWeight.Normal, fontSize = 26.sp,
            lineHeight = 32.sp, letterSpacing = (-0.2).sp,
        ),
        headlineSmall = TextStyle(
            fontWeight = FontWeight.SemiBold, fontSize = 22.sp, lineHeight = 28.sp,
            letterSpacing = (-0.2).sp,
        ),
        titleLarge = TextStyle(
            fontWeight = FontWeight.SemiBold, fontSize = 18.sp, lineHeight = 24.sp,
            letterSpacing = (-0.1).sp,
        ),
        titleMedium = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 15.sp, lineHeight = 21.sp),
        titleSmall = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 13.sp, lineHeight = 18.sp),
        bodyLarge = TextStyle(fontSize = 15.sp, lineHeight = 22.sp),
        bodyMedium = TextStyle(fontSize = 14.sp, lineHeight = 20.sp),
        bodySmall = TextStyle(fontSize = 12.5.sp, lineHeight = 17.sp),
        labelLarge = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 14.sp, lineHeight = 18.sp),
        labelMedium = TextStyle(fontWeight = FontWeight.Medium, fontSize = 12.5.sp, lineHeight = 16.sp),
        labelSmall = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 11.sp, lineHeight = 14.sp, letterSpacing = 0.6.sp),
    )
}

private val FlowShapes = Shapes(
    extraSmall = RoundedCornerShape(8.dp),
    small = RoundedCornerShape(12.dp),
    medium = RoundedCornerShape(16.dp),
    large = RoundedCornerShape(22.dp),
    extraLarge = RoundedCornerShape(28.dp),
)

@Composable
fun FlowTheme(darkTheme: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = if (darkTheme) DarkColors else LightColors,
        typography = FlowTypography,
        shapes = FlowShapes,
        content = content,
    )
}
