package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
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
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.TextButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.TaxProfile
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowTextField
import kotlinx.coroutines.launch

@Composable
fun TaxProfileScreen(app: AppContainer, employeeId: String, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var tp by remember { mutableStateOf(TaxProfile(employee_id = employeeId)) }
    var loading by remember { mutableStateOf(true) }
    var saving by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }

    var fedExempt by rememberSaveable { mutableStateOf(false) }
    var ficaExempt by rememberSaveable { mutableStateOf(false) }
    var stateExempt by rememberSaveable { mutableStateOf(false) }
    var futaExempt by rememberSaveable { mutableStateOf(false) }
    var filingStatus by rememberSaveable { mutableStateOf("single") }
    var allowances by rememberSaveable { mutableStateOf("0") }
    var extraWithholding by rememberSaveable { mutableStateOf("") }
    var stateCode by rememberSaveable { mutableStateOf("") }
    var guaranteedNet by rememberSaveable { mutableStateOf("") }

    fun apply(t: TaxProfile) {
        tp = t
        fedExempt = t.fed_exempt
        ficaExempt = t.fica_exempt
        stateExempt = t.state_exempt
        futaExempt = t.futa_exempt
        filingStatus = t.filing_status.ifBlank { "single" }
        allowances = t.allowances.toString()
        extraWithholding = if (t.extra_withholding_cents != 0L) (t.extra_withholding_cents / 100.0).toString() else ""
        stateCode = t.state_code
        guaranteedNet = if (t.guaranteed_net_cents != 0L) (t.guaranteed_net_cents / 100.0).toString() else ""
    }

    fun load() {
        scope.launch {
            loading = true
            error = ""
            try { apply(repo.taxProfile(employeeId)) } catch (e: ApiException) { error = e.message } finally { loading = false }
        }
    }
    LaunchedEffect(employeeId) { load() }

    Column(modifier = Modifier.fillMaxSize().background(MaterialTheme.colorScheme.background).statusBarsPadding().navigationBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp)) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(top = 8.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("Tax profile", style = MaterialTheme.typography.headlineLarge)
                Text("Per-person tax treatment", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        Spacer(Modifier.height(8.dp))
        if (error.isNotBlank()) { ErrorBanner(error, onRetry = { load() }); Spacer(Modifier.height(12.dp)) }
        if (notice.isNotBlank()) {
            FlowCard(containerColor = MaterialTheme.colorScheme.primaryContainer) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(notice, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.weight(1f))
                    TextButton(onClick = { notice = "" }) { Text("OK") }
                }
            }
            Spacer(Modifier.height(12.dp))
        }
        if (loading) {
            FlowCard { Row(verticalAlignment = Alignment.CenterVertically) { CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp); Spacer(Modifier.width(10.dp)); Text("Loading…", style = MaterialTheme.typography.bodyMedium) } }
        } else {
            FlowCard {
                Text("Exemptions", style = MaterialTheme.typography.titleSmall)
                Spacer(Modifier.height(6.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Checkbox(checked = fedExempt, onCheckedChange = { fedExempt = it }); Text("Federal exempt")
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Checkbox(checked = ficaExempt, onCheckedChange = { ficaExempt = it }); Text("FICA exempt")
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Checkbox(checked = stateExempt, onCheckedChange = { stateExempt = it }); Text("State exempt")
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Checkbox(checked = futaExempt, onCheckedChange = { futaExempt = it }); Text("FUTA exempt")
                }
            }
            Spacer(Modifier.height(12.dp))
            FlowCard {
                FlowTextField(value = filingStatus, onValueChange = { filingStatus = it }, label = "Filing status", enabled = !saving)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = allowances, onValueChange = { allowances = it }, label = "Allowances", enabled = !saving, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number))
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = stateCode, onValueChange = { stateCode = it }, label = "State code", enabled = !saving)
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = extraWithholding, onValueChange = { extraWithholding = it }, label = "Extra withholding (major units)", enabled = !saving, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal))
                Spacer(Modifier.height(12.dp))
                FlowTextField(value = guaranteedNet, onValueChange = { guaranteedNet = it }, label = "Guaranteed net (major units)", enabled = !saving, keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal))
            }
            Spacer(Modifier.height(18.dp))
            FlowButton(
                text = if (saving) "Saving…" else "Save tax profile",
                loading = saving,
                enabled = !saving,
                onClick = {
                    saving = true
                    error = ""
                    scope.launch {
                        try {
                            repo.saveTaxProfile(
                                employeeId,
                                TaxProfile(
                                    employee_id = employeeId,
                                    fed_exempt = fedExempt,
                                    fica_exempt = ficaExempt,
                                    state_exempt = stateExempt,
                                    futa_exempt = futaExempt,
                                    filing_status = filingStatus,
                                    allowances = allowances.toIntOrNull() ?: 0,
                                    extra_withholding_cents = ((extraWithholding.toDoubleOrNull() ?: 0.0) * 100).toLong(),
                                    state_code = stateCode,
                                    guaranteed_net_cents = ((guaranteedNet.toDoubleOrNull() ?: 0.0) * 100).toLong(),
                                ).let { it },
                            )
                            notice = "Tax profile saved."
                        } catch (e: ApiException) {
                            error = e.message
                        } finally { saving = false }
                    }
                },
            )
            Spacer(Modifier.height(28.dp))
        }
    }
}
