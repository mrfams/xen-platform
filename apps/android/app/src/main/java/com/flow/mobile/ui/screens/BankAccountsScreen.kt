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
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.BankAccount
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.FlowSelect
import com.flow.mobile.ui.FlowTextField
import com.flow.mobile.ui.MoneyField
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.SelectOption
import com.flow.mobile.data.RefCurrency
import kotlinx.coroutines.launch

@Composable
fun BankAccountsScreen(app: AppContainer, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var items by remember { mutableStateOf<List<BankAccount>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var refreshing by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }

    var addSheet by remember { mutableStateOf(false) }
    var code by remember { mutableStateOf("") }
    var name by remember { mutableStateOf("") }
    var currency by remember { mutableStateOf("") }
    var accountCode by remember { mutableStateOf("") }
    var openingCents by remember { mutableStateOf(0L) }
    var busy by remember { mutableStateOf(false) }
    var addError by remember { mutableStateOf("") }
    var currencies by remember { mutableStateOf<List<RefCurrency>>(emptyList()) }

    fun load() {
        scope.launch {
            refreshing = true
            error = ""
            try { items = repo.bankAccounts() } catch (e: ApiException) { error = e.message } finally { loading = false; refreshing = false }
        }
    }
    LaunchedEffect(Unit) {
        load()
        try { currencies = repo.reference().currencies } catch (_: Exception) { }
        try {
            val orgCur = repo.me().organization?.currency.orEmpty()
            if (orgCur.isNotBlank() && currency.isBlank()) currency = orgCur
        } catch (_: Exception) { }
    }
    val currencyOptions = currencies.sortedBy { it.code }.map { SelectOption(it.code, it.code, it.name) }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding()) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("Bank accounts", style = MaterialTheme.typography.headlineLarge)
                Text("Cash and bank accounts", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            if (refreshing) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = {
                addError = ""
                addSheet = true
            }) {
                Icon(Icons.Rounded.Add, contentDescription = "Add", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            IconButton(onClick = { load() }, enabled = !refreshing) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        if (error.isNotBlank()) {
            Column(modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp)) { ErrorBanner(error, onRetry = { load() }) }
        }
        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 8.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (loading) {
                item { FlowCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } } }
            } else if (items.isEmpty()) {
                item { EmptyState(icon = Icons.Rounded.Refresh, title = "No accounts", body = "Bank accounts appear here.") }
            } else {
                items(items, key = { it.id }) { b ->
                    FlowCard {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text("${b.code} ${b.name}".trim(), style = MaterialTheme.typography.titleSmall)
                                Text("Currency ${b.currency}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                            }
                            Text(Formats.money(b.opening_cents, b.currency.ifBlank { null }), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                        }
                    }
                }
            }
        }
    }

    if (addSheet) {
        @OptIn(ExperimentalMaterial3Api::class)
        ModalBottomSheet(onDismissRequest = { if (!busy) addSheet = false }, containerColor = MaterialTheme.colorScheme.surface, dragHandle = null) {
            Column(modifier = Modifier.fillMaxWidth().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp)) {
                Text("Add bank account", style = MaterialTheme.typography.headlineMedium)
                Spacer(Modifier.height(12.dp))
                if (addError.isNotBlank()) { ErrorBanner(addError); Spacer(Modifier.height(10.dp)) }
                FlowTextField(value = code, onValueChange = { code = it; addError = "" }, label = "Code", enabled = !busy)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = name, onValueChange = { name = it; addError = "" }, label = "Name", enabled = !busy)
                Spacer(Modifier.height(12.dp))
                FlowSelect(
                    label = "Currency",
                    value = currency,
                    options = currencyOptions,
                    onPick = { currency = it; addError = "" },
                    placeholder = if (currencyOptions.isEmpty()) "Currency list unavailable" else "Choose a currency",
                    enabled = !busy && currencyOptions.isNotEmpty(),
                    searchable = true,
                )
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = accountCode, onValueChange = { accountCode = it; addError = "" }, label = "Account code", enabled = !busy)
                Spacer(Modifier.height(12.dp))
                MoneyField(valueCents = openingCents, onValueChangeCents = { openingCents = it; addError = "" }, currencyCode = currency.ifBlank { null }, label = "Opening balance", enabled = !busy)
                Spacer(Modifier.height(16.dp))
                FlowButton(
                    text = if (busy) "Saving…" else "Create account",
                    loading = busy,
                    enabled = !busy,
                    onClick = {
                        if (code.trim().isBlank() || name.trim().isBlank()) { addError = "Code and name are required."; return@FlowButton }
                        if (currency.trim().isBlank()) { addError = "Choose a currency."; return@FlowButton }
                        busy = true
                        addError = ""
                        scope.launch {
                            try {
                                val minor = openingCents
                                repo.createBankAccount(code, name, currency, accountCode, minor)
                                addSheet = false
                                load()
                            } catch (e: ApiException) { addError = e.message } finally { busy = false }
                        }
                    },
                )
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = { if (!busy) addSheet = false }, modifier = Modifier.fillMaxWidth()) { Text("Cancel") }
                Spacer(Modifier.height(8.dp))
            }
        }
    }
}
