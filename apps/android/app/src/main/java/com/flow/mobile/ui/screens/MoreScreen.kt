package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

data class MoreEntry(val label: String, val desc: String, val onClick: () -> Unit)

@Composable
fun MoreScreen(
    onBack: () -> Unit,
    people: List<MoreEntry> = emptyList(),
    money: List<MoreEntry> = emptyList(),
    ops: List<MoreEntry> = emptyList(),
    settings: List<MoreEntry> = emptyList(),
) {
    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("More", style = MaterialTheme.typography.headlineLarge)
                Text("All sections", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        LazyColumn(
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (people.isNotEmpty()) {
                item { SectionHeader("People") }
                items(people.size) { i -> MoreRow(people[i]) }
            }
            if (money.isNotEmpty()) {
                item { SectionHeader("Money") }
                items(money.size) { i -> MoreRow(money[i]) }
            }
            if (ops.isNotEmpty()) {
                item { SectionHeader("Operations") }
                items(ops.size) { i -> MoreRow(ops[i]) }
            }
            if (settings.isNotEmpty()) {
                item { SectionHeader("Settings") }
                items(settings.size) { i -> MoreRow(settings[i]) }
            }
        }
    }
}

@Composable
private fun SectionHeader(text: String) {
    Text(text, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.SemiBold, modifier = Modifier.padding(top = 8.dp))
}

@Composable
private fun MoreRow(e: MoreEntry) {
    androidx.compose.material3.Card(
        onClick = e.onClick,
        modifier = androidx.compose.ui.Modifier.fillMaxWidth(),
    ) {
        Column(modifier = androidx.compose.ui.Modifier.padding(14.dp)) {
            Text(e.label, style = MaterialTheme.typography.titleSmall)
            Text(e.desc, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}
