package com.xeem.mobile.ui.screens

import android.content.ActivityNotFoundException
import android.content.Context
import android.content.Intent
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.OpenInNew
import androidx.compose.material.icons.rounded.Share
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.core.content.FileProvider
import com.xeem.mobile.data.ApiException
import com.xeem.mobile.data.AppContainer
import com.xeem.mobile.data.SelfPayslip
import com.xeem.mobile.ui.DividerLine
import com.xeem.mobile.ui.ErrorBanner
import com.xeem.mobile.ui.XeemButton
import com.xeem.mobile.ui.XeemCard
import com.xeem.mobile.ui.XeemSecondaryButton
import com.xeem.mobile.ui.Formats
import com.xeem.mobile.ui.PillTone
import com.xeem.mobile.ui.ScreenTitle
import com.xeem.mobile.ui.StatusPill
import com.xeem.mobile.ui.parsePayslipBody
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File

@Composable
fun PayslipDetailScreen(app: AppContainer, payslipId: String, onBack: () -> Unit) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val repo = app.repository
    val currency = remember { app.session.cachedMe()?.organization?.currency.orEmpty() }

    var payslip by remember { mutableStateOf<SelfPayslip?>(null) }
    var loading by remember { mutableStateOf(true) }
    var error by remember { mutableStateOf("") }
    var pdfBusy by remember { mutableStateOf("") }
    var pdfError by remember { mutableStateOf("") }

    LaunchedEffect(payslipId) {
        loading = true
        error = ""
        try {
            val list = repo.payslips()
            payslip = list.firstOrNull { it.id == payslipId }
            if (payslip == null) error = "This payslip could not be found."
        } catch (e: ApiException) {
            payslip = repo.cachedPayslips()?.firstOrNull { it.id == payslipId }
            if (payslip == null) error = e.message
        } finally { loading = false }
    }

    fun handlePdf(share: Boolean) {
        val p = payslip ?: return
        if (p.line_id.isBlank() || pdfBusy.isNotBlank()) return
        pdfBusy = if (share) "share" else "open"
        pdfError = ""
        scope.launch {
            try {
                val bytes = withContext(Dispatchers.IO) { repo.payslipPdf(p.line_id) }
                val dir = File(context.cacheDir, "pdf").apply { mkdirs() }
                val file = File(dir, "payslip-${p.line_id}.pdf")
                withContext(Dispatchers.IO) { file.writeBytes(bytes) }
                val uri = FileProvider.getUriForFile(context, "${context.packageName}.fileprovider", file)
                if (share) {
                    val send = Intent(Intent.ACTION_SEND).apply {
                        type = "application/pdf"
                        putExtra(Intent.EXTRA_STREAM, uri)
                        putExtra(Intent.EXTRA_SUBJECT, "Payslip ${Formats.dateRange(p.period_start, p.period_end)}")
                        addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                    }
                    context.startActivity(Intent.createChooser(send, "Share payslip"))
                } else {
                    val view = Intent(Intent.ACTION_VIEW).apply {
                        setDataAndType(uri, "application/pdf")
                        addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                    }
                    try {
                        context.startActivity(view)
                    } catch (_: ActivityNotFoundException) {
                        val send = Intent(Intent.ACTION_SEND).apply {
                            type = "application/pdf"
                            putExtra(Intent.EXTRA_STREAM, uri)
                            addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
                        }
                        context.startActivity(Intent.createChooser(send, "Open payslip with…"))
                    }
                }
            } catch (e: Exception) {
                pdfError = when (e) {
                    is ApiException -> e.message
                    else -> "Could not open the PDF on this phone. Try Share instead."
                }
            } finally { pdfBusy = "" }
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .statusBarsPadding(),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 8.dp, top = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Text("Payslip", style = MaterialTheme.typography.titleLarge, modifier = Modifier.weight(1f))
            if (payslip != null) {
                IconButton(onClick = { handlePdf(true) }, enabled = pdfBusy.isBlank()) {
                    if (pdfBusy == "share") CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
                    else Icon(Icons.Rounded.Share, contentDescription = "Share payslip", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                }
            }
        }

        when {
            loading -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(strokeWidth = 2.5.dp, modifier = Modifier.size(28.dp))
            }
            payslip == null -> Column(Modifier.padding(20.dp)) {
                if (error.isNotBlank()) ErrorBanner(error)
            }
            else -> {
                val p = payslip!!
                val rows = parsePayslipBody(p.body, currency)
                val net = rows.firstOrNull { it.label.lowercase().contains("net pay") }
                LazyColumn(
                    modifier = Modifier.fillMaxSize(),
                    contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 4.dp, bottom = 30.dp),
                    verticalArrangement = Arrangement.spacedBy(14.dp),
                ) {
                    item {
                        XeemCard(containerColor = MaterialTheme.colorScheme.primary) {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Text(
                                    p.label.ifBlank { "Payslip" },
                                    style = MaterialTheme.typography.titleSmall,
                                    color = MaterialTheme.colorScheme.onPrimary.copy(alpha = 0.85f),
                                    modifier = Modifier.weight(1f),
                                )
                                StatusPill(statusLabel(p.status), PillTone.Lime)
                            }
                            Spacer(Modifier.height(14.dp))
                            Text(
                                net?.value ?: Formats.money(0, currency),
                                style = MaterialTheme.typography.displaySmall,
                                color = MaterialTheme.colorScheme.onPrimary,
                            )
                            Spacer(Modifier.height(4.dp))
                            Text(
                                "Net pay",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onPrimary.copy(alpha = 0.8f),
                            )
                            Spacer(Modifier.height(16.dp))
                            DividerLine()
                            Spacer(Modifier.height(12.dp))
                            Row {
                                Column(modifier = Modifier.weight(1f)) {
                                    Text("PERIOD", style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onPrimary.copy(alpha = 0.7f))
                                    Spacer(Modifier.height(3.dp))
                                    Text(
                                        Formats.dateRange(p.period_start, p.period_end),
                                        style = MaterialTheme.typography.bodyMedium,
                                        color = MaterialTheme.colorScheme.onPrimary,
                                    )
                                }
                                Column(modifier = Modifier.weight(1f)) {
                                    Text("PAY DATE", style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onPrimary.copy(alpha = 0.7f))
                                    Spacer(Modifier.height(3.dp))
                                    Text(
                                        Formats.date(p.pay_date),
                                        style = MaterialTheme.typography.bodyMedium,
                                        color = MaterialTheme.colorScheme.onPrimary,
                                    )
                                }
                            }
                        }
                    }

                    item {
                        XeemCard {
                            Row(
                                modifier = Modifier.fillMaxWidth().padding(bottom = 8.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Icon(Icons.Rounded.Description, contentDescription = null, tint = MaterialTheme.colorScheme.primary, modifier = Modifier.size(19.dp))
                                Spacer(Modifier.width(8.dp))
                                Text("Payslip breakdown", style = MaterialTheme.typography.titleMedium)
                            }
                            rows.forEachIndexed { index, r ->
                                if (r.label.isBlank()) {
                                    Text(
                                        r.value,
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                                        modifier = Modifier.padding(top = 10.dp),
                                    )
                                } else {
                                    if (index > 0 && rows[index - 1].label.isNotBlank() && r.isTotal) DividerLine()
                                    Row(
                                        modifier = Modifier.fillMaxWidth().padding(vertical = 8.dp),
                                        verticalAlignment = Alignment.Top,
                                    ) {
                                        Text(
                                            r.label,
                                            style = MaterialTheme.typography.bodyMedium,
                                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                                            modifier = Modifier.weight(1f),
                                        )
                                        Spacer(Modifier.width(14.dp))
                                        Text(
                                            r.value,
                                            style = if (r.isTotal) MaterialTheme.typography.titleMedium else MaterialTheme.typography.bodyMedium,
                                            fontWeight = if (r.isTotal) FontWeight.SemiBold else FontWeight.Medium,
                                            color = MaterialTheme.colorScheme.onSurface,
                                            textAlign = androidx.compose.ui.text.style.TextAlign.End,
                                        )
                                    }
                                    if (r.label.lowercase().contains("net pay")) DividerLine()
                                }
                            }
                        }
                    }

                    if (pdfError.isNotBlank()) {
                        item { ErrorBanner(pdfError) }
                    }

                    item {
                        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                            XeemButton(
                                text = if (pdfBusy == "open") "Preparing PDF…" else "Open PDF",
                                onClick = { handlePdf(false) },
                                loading = pdfBusy == "open",
                                icon = Icons.Rounded.OpenInNew,
                                enabled = pdfBusy.isBlank(),
                            )
                            XeemSecondaryButton(
                                text = if (pdfBusy == "share") "Preparing PDF…" else "Share PDF",
                                onClick = { handlePdf(true) },
                                loading = pdfBusy == "share",
                                enabled = pdfBusy.isBlank(),
                                icon = Icons.Rounded.Share,
                                modifier = Modifier.fillMaxWidth(),
                            )
                        }
                    }

                    item {
                        Text(
                            "Amounts are shown in ${currency.ifBlank { "your company currency" }}. The PDF is the official copy from Xeem.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }
        }
    }
}
