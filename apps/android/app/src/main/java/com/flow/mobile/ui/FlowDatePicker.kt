package com.flow.mobile.ui

import androidx.compose.material3.DatePicker
import androidx.compose.material3.DatePickerDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberDatePickerState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import java.time.Instant
import java.time.LocalDate
import java.time.ZoneId

/**
 * Reusable date picker. Shows FlowDateField; tapping opens Material3 DatePickerDialog.
 * Returns ISO date (yyyy-MM-dd) via onPick.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun FlowDatePicker(
    label: String,
    value: String,
    onPick: (String) -> Unit,
    modifier: Modifier = Modifier,
    placeholder: String = "Choose a date",
    enabled: Boolean = true,
    error: String? = null,
) {
    var open by remember { mutableStateOf(false) }
    val initialMillis = Formats.parseDate(value)?.atStartOfDay(ZoneId.systemDefault())?.toInstant()?.toEpochMilli()
    val state = rememberDatePickerState(initialSelectedDateMillis = initialMillis)

    FlowDateField(
        label = label,
        value = if (value.isNotBlank()) Formats.date(value) else "",
        onClick = { if (enabled) open = true },
        modifier = modifier,
        placeholder = placeholder,
        enabled = enabled,
        error = error,
    )

    if (open) {
        DatePickerDialog(
            onDismissRequest = { open = false },
            confirmButton = {
                TextButton(onClick = {
                    val millis = state.selectedDateMillis
                    if (millis != null) {
                        val ld = Instant.ofEpochMilli(millis).atZone(ZoneId.systemDefault()).toLocalDate()
                        onPick(ld.toString())
                    }
                    open = false
                }) { Text("OK") }
            },
            dismissButton = {
                TextButton(onClick = { open = false }) { Text("Cancel") }
            },
        ) {
            DatePicker(state = state)
        }
    }
}