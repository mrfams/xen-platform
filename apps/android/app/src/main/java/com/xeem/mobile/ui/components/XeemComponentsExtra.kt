package com.xeem.mobile.ui

import java.text.NumberFormat
import java.util.Locale
import kotlinx.serialization.json.Json

val PrettyJson = Json { prettyPrint = true }

data class PayslipRow(val label: String, val value: String, val isTotal: Boolean = false)

/**
 * Parses the server's payslip text into key/value rows. Amounts are stored in
 * minor units (cents) in the payslip text, so numeric values are shown as
 * money with the organization currency. Non-numeric lines stay as text.
 */
fun parsePayslipBody(body: String, currency: String): List<PayslipRow> {
    val rows = mutableListOf<PayslipRow>()
    body.lines().forEach { raw ->
        val line = raw.trim()
        if (line.isBlank()) return@forEach
        val idx = line.indexOf(':')
        if (idx <= 0) {
            rows += PayslipRow("", line)
            return@forEach
        }
        val label = line.substring(0, idx).trim()
        val valueRaw = line.substring(idx + 1).trim()
        val numeric = valueRaw.toLongOrNull()
        val value = if (numeric != null) Formats.money(numeric, currency) else valueRaw
        val total = label.lowercase().contains("net pay") || label.lowercase().contains("gross pay") || label.lowercase().contains("total")
        rows += PayslipRow(label, value, total)
    }
    return rows
}

fun netFromPayslip(body: String): Long? {
    body.lines().forEach { raw ->
        val line = raw.trim()
        val idx = line.indexOf(':')
        if (idx > 0) {
            val label = line.substring(0, idx).trim().lowercase()
            if (label == "net pay" || label == "net") {
                line.substring(idx + 1).trim().toLongOrNull()?.let { return it }
            }
        }
    }
    return null
}

fun plainNumber(value: Long): String = NumberFormat.getIntegerInstance(Locale.US).format(value)
