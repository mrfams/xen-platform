package com.xeem.mobile.ui

import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.OffsetMapping
import androidx.compose.ui.text.input.TransformedText
import androidx.compose.ui.text.input.VisualTransformation
import com.xeem.mobile.ui.Formats
import java.math.BigDecimal
import java.math.RoundingMode

/**
 * Money input in MAJOR units, backed by cents.
 *
 * Mirrors the web MoneyInput: the user types "12.50", we store 1250 cents.
 * Currency drives the decimal places (most use 2; JPY uses 0).
 *
 * Only digits, a single decimal separator and an optional leading minus are
 * accepted; letters and other symbols are dropped. A thousands separator is
 * shown while typing via a visual transformation, so the underlying value
 * stays a clean number.
 */
@Composable
fun MoneyField(
    valueCents: Long,
    onValueChangeCents: (Long) -> Unit,
    currencyCode: String?,
    label: String,
    modifier: Modifier = Modifier,
    placeholder: String? = null,
    error: String? = null,
    enabled: Boolean = true,
    leadingIcon: @Composable (() -> Unit)? = null,
) {
    val digits = currencyDigits(currencyCode)
    var text by remember { mutableStateOf("") }
    var lastCents by remember { mutableStateOf(valueCents) }

    LaunchedEffect(valueCents) {
        if (valueCents != lastCents) {
            lastCents = valueCents
            text = majorString(valueCents, digits)
        }
    }
    LaunchedEffect(Unit) {
        if (text.isEmpty() && valueCents != 0L) {
            text = majorString(valueCents, digits)
            lastCents = valueCents
        }
    }

    XeemTextField(
        value = text,
        onValueChange = { raw ->
            val cleaned = sanitizeMoneyInput(raw)
            text = cleaned
            val cents = majorToCents(cleaned, digits)
            lastCents = cents
            onValueChangeCents(cents)
        },
        label = label,
        modifier = modifier,
        placeholder = placeholder,
        error = error,
        enabled = enabled,
        singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
        leadingIcon = leadingIcon,
        visualTransformation = ThousandsSeparatorTransformation(),
    )
}

private fun currencyDigits(code: String?): Int {
    val c = code?.uppercase().orEmpty()
    return try {
        if (c.isBlank()) 2 else java.util.Currency.getInstance(c).defaultFractionDigits.takeIf { it >= 0 } ?: 2
    } catch (_: Exception) {
        2
    }
}

private fun majorString(cents: Long, digits: Int): String {
    val bd = BigDecimal(cents).movePointLeft(digits).setScale(digits, RoundingMode.HALF_UP)
    return bd.toPlainString()
}

private fun sanitizeMoneyInput(raw: String): String {
    val sb = StringBuilder()
    var seenDot = false
    var seenMinus = false
    for (ch in raw) {
        when {
            ch.isDigit() -> sb.append(ch)
            (ch == '.' || ch == ',') && !seenDot -> { sb.append('.'); seenDot = true }
            ch == '-' && sb.isEmpty() && !seenMinus -> { sb.append('-'); seenMinus = true }
        }
    }
    // drop thousand separators that a paste may include
    return sb.toString()
}

private fun majorToCents(raw: String, digits: Int): Long {
    val cleaned = raw.trim()
    if (cleaned.isBlank() || cleaned == "-" || cleaned == ".") return 0L
    return try {
        val bd = BigDecimal(cleaned).multiply(BigDecimal.TEN.pow(digits)).setScale(0, RoundingMode.HALF_UP)
        bd.longValueExact()
    } catch (_: Exception) {
        0L
    }
}

private class ThousandsSeparatorTransformation : VisualTransformation {
    override fun filter(text: AnnotatedString): TransformedText {
        val raw = text.text
        if (raw.isBlank()) return TransformedText(text, OffsetMapping.Identity)
        val negative = raw.startsWith("-")
        val body = if (negative) raw.substring(1) else raw
        val dotIdx = body.indexOf('.')
        val intPart = if (dotIdx >= 0) body.substring(0, dotIdx) else body
        val fracPart = if (dotIdx >= 0) body.substring(dotIdx) else ""

        val formattedInt = StringBuilder()
        val len = intPart.length
        for (k in intPart.indices) {
            if (k > 0 && (len - k) % 3 == 0) formattedInt.append(',')
            formattedInt.append(intPart[k])
        }
        val transformed = (if (negative) "-" else "") + formattedInt.toString() + fracPart

        val mapping = IntArray(raw.length + 1)
        mapping[0] = 0
        val baseO = if (negative) 1 else 0
        val baseT = if (negative) 1 else 0
        if (negative) mapping[1] = 1
        var ti = baseT
        for (k in 0 until intPart.length) {
            if (k > 0 && (intPart.length - k) % 3 == 0) ti++
            ti++
            mapping[baseO + k + 1] = ti
        }
        val intFormattedLen = formattedInt.length
        for (k in 0 until fracPart.length) {
            ti++
            mapping[baseO + intPart.length + k + 1] = baseT + intFormattedLen + k + 1
        }
        if (mapping[raw.length] != transformed.length) mapping[raw.length] = transformed.length

        val prefixNonComma = IntArray(transformed.length + 1)
        prefixNonComma[0] = 0
        for (j in transformed.indices) {
            prefixNonComma[j + 1] = prefixNonComma[j] + if (transformed[j] == ',') 0 else 1
        }
        val transToOrig = IntArray(transformed.length + 1)
        for (j in 0..transformed.length) {
            transToOrig[j] = prefixNonComma[j].coerceAtMost(raw.length)
        }

        val offsetMapping = object : OffsetMapping {
            override fun originalToTransformed(offset: Int): Int =
                mapping[offset.coerceIn(0, raw.length)]
            override fun transformedToOriginal(offset: Int): Int =
                transToOrig[offset.coerceIn(0, transformed.length)]
        }
        return TransformedText(AnnotatedString(transformed), offsetMapping)
    }
}

/**
 * Generic numeric input. Filters out non-numeric characters so letters cannot
 * be entered. Use [decimal] = true for fractional values.
 */
@Composable
fun NumberField(
    value: String,
    onValueChange: (String) -> Unit,
    label: String,
    modifier: Modifier = Modifier,
    placeholder: String? = null,
    error: String? = null,
    enabled: Boolean = true,
    decimal: Boolean = false,
    singleLine: Boolean = true,
) {
    XeemTextField(
        value = value,
        onValueChange = { raw ->
            val sb = StringBuilder()
            var seenDot = false
            for (ch in raw) {
                if (ch.isDigit()) sb.append(ch)
                else if (decimal && (ch == '.' || ch == ',') && !seenDot) {
                    sb.append('.')
                    seenDot = true
                }
            }
            onValueChange(sb.toString())
        },
        label = label,
        modifier = modifier,
        placeholder = placeholder,
        error = error,
        enabled = enabled,
        singleLine = singleLine,
        keyboardOptions = KeyboardOptions(keyboardType = if (decimal) KeyboardType.Decimal else KeyboardType.Number),
    )
}
