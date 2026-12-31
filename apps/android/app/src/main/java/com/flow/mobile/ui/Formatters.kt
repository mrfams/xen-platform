package com.flow.mobile.ui

import java.text.NumberFormat
import java.time.Instant
import java.time.LocalDate
import java.time.LocalDateTime
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.ZonedDateTime
import java.time.format.DateTimeFormatter
import java.time.format.TextStyle
import java.util.Currency
import java.util.Locale

object Formats {

    private val timeFmt = DateTimeFormatter.ofPattern("h:mm a", Locale.getDefault())
    private val dayFmt = DateTimeFormatter.ofPattern("EEE, d MMM", Locale.getDefault())
    private val fullDateFmt = DateTimeFormatter.ofPattern("d MMM yyyy", Locale.getDefault())
    private val shortDateFmt = DateTimeFormatter.ofPattern("d MMM", Locale.getDefault())

    /** Server timestamps come as timestamptz text or RFC3339. Parse what we get. */
    fun parseInstant(raw: String?): Instant? {
        if (raw.isNullOrBlank()) return null
        var s = raw.trim().replace(" ", "T")
        // "+00" -> "+00:00"
        if (Regex(".*[+-]\\d{2}$").matches(s)) s += ":00"
        try { return OffsetDateTime.parse(s).toInstant() } catch (_: Exception) {}
        try { return Instant.parse(s) } catch (_: Exception) {}
        try { return ZonedDateTime.parse(s).toInstant() } catch (_: Exception) {}
        try { return LocalDateTime.parse(s).atZone(ZoneId.systemDefault()).toInstant() } catch (_: Exception) {}
        try { return LocalDate.parse(s.substring(0, minOf(10, s.length))).atStartOfDay(ZoneId.systemDefault()).toInstant() } catch (_: Exception) {}
        return null
    }

    fun parseDate(raw: String?): LocalDate? {
        if (raw.isNullOrBlank()) return null
        return try { LocalDate.parse(raw.trim().take(10)) } catch (_: Exception) { null }
    }

    fun time(instant: Instant?, zone: ZoneId = ZoneId.systemDefault()): String =
        instant?.atZone(zone)?.format(timeFmt) ?: "—"

    fun timeOf(raw: String?): String = time(parseInstant(raw))

    fun dayLabel(raw: String?): String {
        val d = parseDate(raw) ?: parseInstant(raw)?.atZone(ZoneId.systemDefault())?.toLocalDate() ?: return "—"
        val today = LocalDate.now()
        return when (d) {
            today -> "Today"
            today.minusDays(1) -> "Yesterday"
            else -> d.format(dayFmt)
        }
    }

    fun date(raw: String?): String = parseDate(raw)?.format(fullDateFmt) ?: raw.orEmpty().ifBlank { "—" }

    fun shortDate(raw: String?): String = parseDate(raw)?.format(shortDateFmt) ?: "—"

    fun dateRange(start: String?, end: String?): String {
        val s = parseDate(start) ?: return "—"
        val e = parseDate(end) ?: return s.format(dayFmt)
        return if (s == e) s.format(dayFmt) else "${s.format(shortDateFmt)} – ${e.format(dayFmt)}"
    }

    fun longDateNow(): String {
        val now = LocalDate.now()
        return "${now.dayOfWeek.getDisplayName(TextStyle.FULL, Locale.getDefault())}, ${now.dayOfMonth} ${now.month.getDisplayName(TextStyle.FULL, Locale.getDefault())}"
    }

    fun greeting(): String {
        val h = java.time.LocalTime.now().hour
        return when {
            h < 12 -> "Good morning"
            h < 17 -> "Good afternoon"
            else -> "Good evening"
        }
    }

    fun money(cents: Long, currencyCode: String?): String {
        val code = currencyCode?.uppercase().orEmpty()
        val cur = try { if (code.isNotBlank()) Currency.getInstance(code) else null } catch (_: Exception) { null }
        val digits = cur?.defaultFractionDigits?.takeIf { it >= 0 } ?: 2
        val divisor = java.math.BigDecimal.TEN.pow(digits)
        val nf = NumberFormat.getCurrencyInstance(Locale.getDefault())
        if (cur != null) {
            nf.currency = cur
            nf.minimumFractionDigits = digits
            nf.maximumFractionDigits = digits
            return nf.format(java.math.BigDecimal(cents).divide(divisor, java.math.RoundingMode.HALF_UP))
        }
        nf.minimumFractionDigits = digits
        nf.maximumFractionDigits = digits
        val num = nf.format(java.math.BigDecimal(cents).divide(divisor, java.math.RoundingMode.HALF_UP))
        return if (code.isNotBlank()) "$code $num" else num
    }

    fun minorFromMajor(value: String, currencyCode: String?): Long {
        val code = currencyCode?.uppercase().orEmpty()
        val cur = try { if (code.isNotBlank()) Currency.getInstance(code) else null } catch (_: Exception) { null }
        val digits = cur?.defaultFractionDigits?.takeIf { it >= 0 } ?: 2
        val n = value.trim().replace(",", "").toDoubleOrNull() ?: 0.0
        return (n * Math.pow(10.0, digits.toDouble())).toLong()
    }

    fun plainAmount(cents: Long, currencyCode: String? = null): String {
        val code = currencyCode?.uppercase().orEmpty()
        val cur = try { if (code.isNotBlank()) Currency.getInstance(code) else null } catch (_: Exception) { null }
        val digits = cur?.defaultFractionDigits?.takeIf { it >= 0 } ?: 2
        val divisor = java.math.BigDecimal.TEN.pow(digits)
        val nf = NumberFormat.getNumberInstance(Locale.getDefault())
        nf.minimumFractionDigits = digits
        nf.maximumFractionDigits = digits
        return nf.format(java.math.BigDecimal(cents).divide(divisor, java.math.RoundingMode.HALF_UP))
    }

    /** Leave is stored in hundredths of a day (2500 = 25 days). */
    fun leaveDays(hundredths: Long): String {
        val whole = hundredths / 100
        val frac = hundredths % 100
        return if (frac == 0L) whole.toString() else {
            val s = "%.2f".format(Locale.US, hundredths / 100.0).trimEnd('0').trimEnd('.')
            s
        }
    }

    fun hours(hundredths: Int): String {
        val totalMinutes = (hundredths * 60L) / 100
        val h = totalMinutes / 60
        val m = totalMinutes % 60
        return if (m == 0L) "${h}h" else "${h}h ${m}m"
    }

    fun durationMinutes(minutes: Long): String {
        if (minutes < 0) return "0m"
        val h = minutes / 60
        val m = minutes % 60
        return if (h == 0L) "${m}m" else "${h}h ${m}m"
    }

    fun relative(raw: String?): String {
        val t = parseInstant(raw) ?: return ""
        val s = (System.currentTimeMillis() - t.toEpochMilli()) / 1000
        return when {
            s < 60 -> "now"
            s < 3600 -> "${s / 60}m"
            s < 86400 -> "${s / 3600}h"
            s < 7 * 86400 -> "${s / 86400}d"
            else -> t.atZone(ZoneId.systemDefault()).toLocalDate().format(shortDateFmt)
        }
    }

    fun initials(first: String, last: String): String {
        val a = first.trim().firstOrNull()?.uppercaseChar() ?: ' '
        val b = last.trim().firstOrNull()?.uppercaseChar() ?: ' '
        return "$a$b".trim().ifBlank { "?" }
    }

    fun roleLabel(role: String): String = when (role.lowercase()) {
        "owner" -> "Owner"
        "admin" -> "Admin"
        "manager" -> "Manager"
        "employee", "member" -> "Employee"
        "viewer" -> "Viewer"
        else -> role.replaceFirstChar { it.uppercase() }.ifBlank { "Member" }
    }

    fun titleCase(raw: String?): String {
        val s = raw?.replace('_', ' ')?.replace('.', ' ')?.trim() ?: return ""
        return s.split(" ").filter { it.isNotBlank() }.joinToString(" ") { it.replaceFirstChar { c -> c.uppercase() } }
    }
}
