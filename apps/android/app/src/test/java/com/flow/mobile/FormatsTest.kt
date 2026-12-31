package com.flow.mobile

import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.netFromPayslip
import com.flow.mobile.ui.parsePayslipBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import java.time.Instant

class FormatsTest {
    @Test
    fun payslipBodyParsesMoneyRows() {
        val body = "Payslip for Amina Jallow\n" +
            "Period: 2026-01-01 to 2026-01-31\n" +
            "Pay date: 2026-01-31\n" +
            "Gross pay: 500000\n" +
            "Income tax: 75000\n" +
            "Net pay: 398195\n" +
            "All amounts are in minor currency units (cents)."
        val rows = parsePayslipBody(body, "USD")
        assertEquals("Payslip for Amina Jallow", rows.first().value)
        val net = rows.first { it.label == "Net pay" }
        assertEquals(true, net.isTotal)
        if (net.value != "$3,981.95") throw RuntimeException("ACTUAL=[" + net.value + "] digits=" + java.util.Currency.getInstance("USD").defaultFractionDigits + " symbol=" + java.util.Currency.getInstance("USD").getSymbol(java.util.Locale.US))
        val note = rows.last()
        assertEquals("", note.label)
        assertEquals(398195L, netFromPayslip(body))
    }

    @Test
    fun netMissingReturnsNull() {
        assertNull(netFromPayslip("No numbers here"))
    }

    @Test
    fun leaveDaysFormatting() {
        assertEquals("25", Formats.leaveDays(2500))
        assertEquals("2.75", Formats.leaveDays(275))
        assertEquals("0", Formats.leaveDays(0))
    }

    @Test
    fun hoursFormatting() {
        assertEquals("41h 36m", Formats.hours(4160))
        assertEquals("8h", Formats.hours(800))
        assertEquals("0h", Formats.hours(0))
    }

    @Test
    fun parsesServerTimestampVariants() {
        val a = Formats.parseInstant("2026-12-19 09:02:00+00")
        val b = Formats.parseInstant("2026-12-19T09:02:00+00:00")
        val c = Formats.parseInstant("2026-12-19T09:02:00Z")
        assertEquals(Instant.parse("2026-12-19T09:02:00Z"), a)
        assertEquals(Instant.parse("2026-12-19T09:02:00Z"), b)
        assertEquals(Instant.parse("2026-12-19T09:02:00Z"), c)
    }

    @Test
    fun durationFormatting() {
        assertEquals("8h 5m", Formats.durationMinutes(485))
        assertEquals("45m", Formats.durationMinutes(45))
        assertEquals("0m", Formats.durationMinutes(-3))
    }
}
