package com.flow.mobile.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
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
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.data.TaxProfile
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSelect
import com.flow.mobile.ui.FlowTextField
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.SelectOption
import com.flow.mobile.ui.SectionHeader
import kotlinx.coroutines.launch

@Composable
private fun ExemptRow(label: String, help: String, checked: Boolean, enabled: Boolean, onChange: (Boolean) -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth().clickable(enabled = enabled) { onChange(!checked) }.padding(vertical = 4.dp),
        verticalAlignment = Alignment.Top,
    ) {
        Checkbox(checked = checked, onCheckedChange = onChange, enabled = enabled)
        Column(modifier = Modifier.weight(1f).padding(top = 10.dp)) {
            Text(label, style = MaterialTheme.typography.bodyMedium)
            Text(help, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@Composable
fun TaxProfileScreen(app: AppContainer, employeeId: String, onBack: () -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var tp by remember { mutableStateOf(TaxProfile(employee_id = employeeId)) }
    var loading by remember { mutableStateOf(true) }
    var saving by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var notice by remember { mutableStateOf("") }
    var country by remember { mutableStateOf("") }
    var currency by remember { mutableStateOf("") }

    var fedExempt by rememberSaveable { mutableStateOf(false) }
    var ficaExempt by rememberSaveable { mutableStateOf(false) }
    var stateExempt by rememberSaveable { mutableStateOf(false) }
    var futaExempt by rememberSaveable { mutableStateOf(false) }
    var filingStatus by rememberSaveable { mutableStateOf("single") }
    var allowances by rememberSaveable { mutableStateOf("0") }
    var extraWithholding by rememberSaveable { mutableStateOf("") }
    var stateCode by rememberSaveable { mutableStateOf("") }
    var guaranteedNet by rememberSaveable { mutableStateOf("") }
    var taxCode by rememberSaveable { mutableStateOf("") }
    var studentLoanPlan by rememberSaveable { mutableStateOf("") }
    var studentLoanThreshold by rememberSaveable { mutableStateOf("") }
    var taxThreshold by rememberSaveable { mutableStateOf("") }

    fun apply(t: TaxProfile) {
        tp = t
        fedExempt = t.fed_exempt
        ficaExempt = t.fica_exempt
        stateExempt = t.state_exempt
        futaExempt = t.futa_exempt
        filingStatus = t.filing_status.ifBlank { "single" }
        allowances = t.allowances.toString()
        extraWithholding = if (t.extra_withholding_cents != 0L) Formats.plainAmount(t.extra_withholding_cents, currency.ifBlank { null }) else ""
        stateCode = t.state_code
        guaranteedNet = if (t.guaranteed_net_cents != 0L) Formats.plainAmount(t.guaranteed_net_cents, currency.ifBlank { null }) else ""
        taxCode = t.tax_code
        studentLoanPlan = t.student_loan_plan
        studentLoanThreshold = if (t.student_loan_threshold_cents != 0L) Formats.plainAmount(t.student_loan_threshold_cents, currency.ifBlank { null }) else ""
        taxThreshold = if (t.tax_threshold_cents != 0L) Formats.plainAmount(t.tax_threshold_cents, currency.ifBlank { null }) else ""
    }

    fun load() {
        scope.launch {
            loading = true
            error = ""
            try { apply(repo.taxProfile(employeeId)) } catch (e: ApiException) { error = e.message } finally { loading = false }
        }
    }
    LaunchedEffect(employeeId) {
        try {
            val org = repo.me().organization
            country = org?.country.orEmpty().uppercase()
            currency = org?.currency.orEmpty()
        } catch (_: Exception) { }
        load()
    }

    val filingOptions = listOf(
        SelectOption("single", "Single"),
        SelectOption("married_joint", "Married, filing together"),
        SelectOption("married_separate", "Married, filing separately"),
        SelectOption("head", "Head of household"),
    )
    val loanOptions = listOf(
        SelectOption("", "No student loan"),
        SelectOption("plan_1", "Plan 1"),
        SelectOption("plan_2", "Plan 2"),
        SelectOption("plan_4", "Plan 4"),
        SelectOption("postgraduate", "Postgraduate loan"),
    )
    val amountLabel = if (currency.isNotBlank()) "($currency)" else "(amount)"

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
                Text("How tax is withheld from this person's pay", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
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
                Text("Before you change anything", style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                Spacer(Modifier.height(4.dp))
                Text(
                    "This page controls the tax taken from this person's pay. Leave the defaults alone unless payroll or your accountant tells you to change them. Wrong values can make pay wrong.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            Spacer(Modifier.height(12.dp))
            SectionHeader("Tax details")
            FlowCard {
                FlowTextField(value = taxCode, onValueChange = { taxCode = it; error = "" }, label = "Tax code", placeholder = "For example 1257L or 0", enabled = !saving)
                Spacer(Modifier.height(4.dp))
                Text("The code your tax office gives this person. Leave blank for the standard code.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                FlowTextField(
                    value = taxThreshold,
                    onValueChange = { taxThreshold = it; error = "" },
                    label = "Annual tax-free amount $amountLabel",
                    placeholder = "Optional",
                    enabled = !saving,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                )
                Spacer(Modifier.height(4.dp))
                Text("Income below this amount is not taxed. Use it only when the country has a personal allowance.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                FlowSelect(label = "Student loan plan", value = studentLoanPlan, options = loanOptions, onPick = { studentLoanPlan = it; error = "" }, enabled = !saving)
                if (studentLoanPlan.isNotBlank()) {
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(
                        value = studentLoanThreshold,
                        onValueChange = { studentLoanThreshold = it; error = "" },
                        label = "Student loan threshold $amountLabel",
                        placeholder = "Optional yearly amount",
                        enabled = !saving,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                    )
                }
                Spacer(Modifier.height(12.dp))
                FlowTextField(
                    value = extraWithholding,
                    onValueChange = { extraWithholding = it; error = "" },
                    label = "Extra tax per pay period $amountLabel",
                    placeholder = "0.00",
                    enabled = !saving,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                )
                Spacer(Modifier.height(4.dp))
                Text("Adds extra tax on top of the normal amount on every pay run.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Spacer(Modifier.height(12.dp))
                FlowTextField(
                    value = guaranteedNet,
                    onValueChange = { guaranteedNet = it; error = "" },
                    label = "Guaranteed net pay per pay period $amountLabel",
                    placeholder = "Optional",
                    enabled = !saving,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Decimal),
                )
                Spacer(Modifier.height(4.dp))
                Text("Use only for a protected take-home amount agreed with this person.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }

            if (country == "US" || country.isBlank()) {
                Spacer(Modifier.height(12.dp))
                SectionHeader("United States details")
                FlowCard {
                    FlowSelect(label = "Filing status", value = filingStatus, options = filingOptions, onPick = { filingStatus = it; error = "" }, enabled = !saving)
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(
                        value = allowances,
                        onValueChange = { allowances = it; error = "" },
                        label = "Allowances",
                        placeholder = "0",
                        enabled = !saving,
                        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                    )
                    Spacer(Modifier.height(4.dp))
                    Text("How many withholding allowances this person claims. Most people use 0.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    Spacer(Modifier.height(12.dp))
                    FlowTextField(value = stateCode, onValueChange = { stateCode = it.filter { ch -> ch.isLetter() }.uppercase().take(2); error = "" }, label = "State (two letters)", placeholder = "For example NY", enabled = !saving)
                }
                Spacer(Modifier.height(12.dp))
                SectionHeader("Exemptions")
                FlowCard {
                    ExemptRow("Federal income tax exempt", "No federal income tax is taken from this person's pay.", fedExempt, !saving) { fedExempt = it }
                    ExemptRow("FICA exempt", "No Social Security or Medicare tax is taken.", ficaExempt, !saving) { ficaExempt = it }
                    ExemptRow("State income tax exempt", "No state income tax is taken.", stateExempt, !saving) { stateExempt = it }
                    ExemptRow("FUTA exempt", "The employer does not pay unemployment tax for this person.", futaExempt, !saving) { futaExempt = it }
                }
            }

            Spacer(Modifier.height(18.dp))
            FlowButton(
                text = if (saving) "Saving…" else "Save tax profile",
                loading = saving,
                enabled = !saving,
                onClick = {
                    val allowInt = allowances.trim().toIntOrNull()
                    if (allowInt == null || allowInt < 0 || allowInt > 20) {
                        error = "Allowances must be a whole number between 0 and 20."
                        return@FlowButton
                    }
                    val extra = if (extraWithholding.isBlank()) 0L else Formats.minorFromMajor(extraWithholding, currency.ifBlank { null })
                    val guaranteed = if (guaranteedNet.isBlank()) 0L else Formats.minorFromMajor(guaranteedNet, currency.ifBlank { null })
                    val threshold = if (taxThreshold.isBlank()) 0L else Formats.minorFromMajor(taxThreshold, currency.ifBlank { null })
                    val loanThreshold = if (studentLoanThreshold.isBlank()) 0L else Formats.minorFromMajor(studentLoanThreshold, currency.ifBlank { null })
                    if (extra < 0 || guaranteed < 0 || threshold < 0 || loanThreshold < 0) {
                        error = "Amounts cannot be negative."
                        return@FlowButton
                    }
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
                                    allowances = allowInt,
                                    extra_withholding_cents = extra,
                                    state_code = stateCode,
                                    guaranteed_net_cents = guaranteed,
                                    tax_code = taxCode,
                                    student_loan_plan = studentLoanPlan,
                                    student_loan_threshold_cents = loanThreshold,
                                    tax_threshold_cents = threshold,
                                ),
                            )
                            notice = "Tax profile saved."
                        } catch (e: ApiException) {
                            error = e.message
                        } catch (_: Exception) {
                            error = "Could not save the tax profile. Try again."
                        } finally { saving = false }
                    }
                },
            )
            Spacer(Modifier.height(28.dp))
        }
    }
}
