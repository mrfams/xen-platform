package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowDatePicker
import com.flow.mobile.ui.FlowTextField
import com.flow.mobile.ui.NumberField
import com.flow.mobile.ui.MoneyField
import kotlinx.coroutines.launch

@Composable
fun InvoiceCreateScreen(app: AppContainer, onBack: () -> Unit, onCreated: () -> Unit = {}) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var number by rememberSaveable { mutableStateOf("") }
    var customer by rememberSaveable { mutableStateOf("") }
    var email by rememberSaveable { mutableStateOf("") }
    var issue by rememberSaveable { mutableStateOf(java.time.LocalDate.now().toString()) }
    var due by rememberSaveable { mutableStateOf(java.time.LocalDate.now().plusDays(30).toString()) }
    var unitCents by rememberSaveable { mutableStateOf(0L) }
    val currency = app.session.cachedMe()?.organization?.currency
    var memo by rememberSaveable { mutableStateOf("") }
    var desc by rememberSaveable { mutableStateOf("") }
    var qty by rememberSaveable { mutableStateOf("1") }
    var send by rememberSaveable { mutableStateOf(false) }
    var saving by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("New invoice", style = MaterialTheme.typography.headlineLarge)
                Text("Create and optionally send", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        Spacer(Modifier.height(8.dp))
        if (error.isNotBlank()) { ErrorBanner(error); Spacer(Modifier.height(12.dp)) }
        FlowCard {
            FlowTextField(value = number, onValueChange = { number = it }, label = "Number")
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = customer, onValueChange = { customer = it }, label = "Customer name")
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = email, onValueChange = { email = it }, label = "Customer email")
            Spacer(Modifier.height(12.dp))
            FlowDatePicker(label = "Issue date", value = issue, onPick = { issue = it })
            Spacer(Modifier.height(12.dp))
            FlowDatePicker(label = "Due date", value = due, onPick = { due = it })
            Spacer(Modifier.height(12.dp))
            FlowTextField(value = memo, onValueChange = { memo = it }, label = "Memo")
        }
        Spacer(Modifier.height(12.dp))
        FlowCard {
            Text("Line", style = MaterialTheme.typography.titleSmall)
            Spacer(Modifier.height(8.dp))
            FlowTextField(value = desc, onValueChange = { desc = it }, label = "Description")
            Spacer(Modifier.height(12.dp))
            NumberField(value = qty, onValueChange = { qty = it }, label = "Quantity", decimal = true)
            Spacer(Modifier.height(12.dp))
            MoneyField(valueCents = unitCents, onValueChangeCents = { unitCents = it }, currencyCode = currency, label = "Unit price")
        }
        Spacer(Modifier.height(18.dp))
        FlowButton(
            text = if (saving) "Saving…" else if (send) "Create and send" else "Create invoice",
            loading = saving,
            enabled = !saving && customer.isNotBlank() && unitCents > 0,
            onClick = {
                saving = true
                error = ""
                scope.launch {
                    try {
                        val line = org.json.JSONObject().apply {
                            put("description", desc)
                            put("quantity", qty)
                            put("unit_cents", unitCents)
                        }
                        val body = org.json.JSONObject().apply {
                            put("number", number)
                            put("customer_name", customer)
                            put("customer_email", email)
                            put("issue_date", issue)
                            put("due_date", due)
                            put("memo", memo)
                            put("send", send)
                            put("lines", org.json.JSONArray().put(line))
                        }.toString()
                        repo.createInvoiceRaw(body)
                        onCreated()
                        onBack()
                    } catch (e: ApiException) {
                        error = e.message
                    } finally { saving = false }
                }
            },
        )
        Spacer(Modifier.height(8.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            androidx.compose.material3.Checkbox(checked = send, onCheckedChange = { send = it })
            Text("Send to customer")
        }
        Spacer(Modifier.height(28.dp))
    }
}
