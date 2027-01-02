package com.flow.mobile.ui.chat

import android.net.Uri
import android.provider.OpenableColumns
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.AttachFile
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.runtime.snapshots.SnapshotStateList
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.flow.mobile.data.AgentPending
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.ui.PrettyJson
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.FlowSecondaryButton
import com.flow.mobile.ui.SkeletonList
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject

private data class Bubble(
    val id: String,
    val role: String,
    val body: String,
    val streaming: Boolean = false,
)

private data class Attachment(val id: String, val name: String)

@Composable
fun ChatConversationScreen(
    app: AppContainer,
    chatId: String,
    onBack: () -> Unit,
    showHeader: Boolean = true,
    initialMessage: String? = null,
    onInitialMessageConsumed: () -> Unit = {},
) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    val context = LocalContext.current
    val listState = rememberLazyListState()

    val bubbles = remember { mutableStateListOf<Bubble>() }
    var title by remember { mutableStateOf("Flow") }
    var pending by remember { mutableStateOf<AgentPending?>(null) }
    var loading by remember { mutableStateOf(true) }
    var sending by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var input by remember { mutableStateOf("") }
    var attachments = remember { mutableStateListOf<Attachment>() }
    var uploading by remember { mutableStateOf(false) }
    var notice by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            loading = true
            error = ""
            try {
                val detail = repo.chat(chatId)
                title = detail.chat.title.ifBlank { "Flow" }
                pending = detail.pending
                bubbles.clear()
                detail.messages.forEach { m ->
                    if (m.role == "user" || m.role == "assistant") {
                        bubbles += Bubble(m.id.ifBlank { "${m.role}-${bubbles.size}" }, m.role, m.body)
                    }
                }
            } catch (e: ApiException) {
                error = e.message
            } finally { loading = false }
        }
    }

    LaunchedEffect(chatId) { load() }

    fun scrollToEnd() {
        scope.launch {
            val n = bubbles.size
            if (n > 0) {
                runCatching { listState.animateScrollToItem(n + 2) }
            }
        }
    }

    LaunchedEffect(bubbles.size, bubbles.lastOrNull()?.body?.length ?: 0, pending) {
        if (!loading && (bubbles.isNotEmpty() || pending != null)) {
            val n = listState.layoutInfo.totalItemsCount
            val target = (n - 1).coerceAtLeast(0)
            if (target >= 0) runCatching { listState.scrollToItem(target) }
        }
    }

    fun runTurn(isResume: Boolean, decisionType: String, message: String, userVisibleText: String?) {
        if (sending) return
        sending = true
        error = ""
        pending = null
        if (userVisibleText != null) {
            bubbles += Bubble("u-${System.currentTimeMillis()}", "user", userVisibleText)
            input = ""
        }
        val draft = Bubble("a-${System.currentTimeMillis()}", "assistant", "", streaming = true)
        bubbles += draft

        fun updateDraft(transform: (String) -> String) {
            val idx = bubbles.indexOfFirst { it.id == draft.id }
            if (idx >= 0) {
                val cur = bubbles[idx]
                bubbles[idx] = cur.copy(body = transform(cur.body))
            }
        }

        scope.launch {
            try {
                val onToken: (String) -> Unit = { t -> updateDraft { it + t } }
                val onPending: (AgentPending) -> Unit = { p -> pending = p }
                val onMessage: (com.flow.mobile.data.AgentMessage) -> Unit = { m ->
                    val idx = bubbles.indexOfFirst { it.id == draft.id }
                    if (idx >= 0) bubbles[idx] = Bubble(m.id.ifBlank { draft.id }, "assistant", m.body)
                }
                val onDone: (AgentPending?) -> Unit = { p ->
                    pending = p
                    val idx = bubbles.indexOfFirst { it.id == draft.id }
                    if (idx >= 0) {
                        val cur = bubbles[idx]
                        if (cur.body.isBlank()) {
                            bubbles[idx] = cur.copy(body = if (p != null) "I need your OK to continue." else "Done.", streaming = false)
                        } else {
                            bubbles[idx] = cur.copy(streaming = false)
                        }
                    }
                }
                val onError: (String) -> Unit = { msg ->
                    error = msg
                    val idx = bubbles.indexOfFirst { it.id == draft.id }
                    if (idx >= 0) {
                        val cur = bubbles[idx]
                        if (cur.body.isBlank()) bubbles.removeAt(idx) else bubbles[idx] = cur.copy(streaming = false)
                    }
                }
                if (isResume) {
                    repo.resumeChat(chatId, decisionType, message, onToken, onPending, onMessage, onDone, onError)
                } else {
                    val fileIds = attachments.map { it.id }
                    attachments.clear()
                    repo.sendChatMessage(chatId, message, fileIds, onToken, onPending, onMessage, onDone, onError)
                }
            } catch (e: ApiException) {
                error = e.message
                val idx = bubbles.indexOfFirst { it.id == draft.id }
                if (idx >= 0) {
                    if (bubbles[idx].body.isBlank()) bubbles.removeAt(idx) else bubbles[idx] = bubbles[idx].copy(streaming = false)
                }
            } catch (e: Exception) {
                error = "Something went wrong. Try again."
                val idx = bubbles.indexOfFirst { it.id == draft.id }
                if (idx >= 0 && bubbles[idx].body.isBlank()) bubbles.removeAt(idx)
            } finally {
                sending = false
            }
        }
    }

    fun send() {
        val text = input.trim()
        if (text.isBlank() && attachments.isEmpty()) return
        if (sending) return
        val shown = if (text.isBlank() && attachments.isNotEmpty()) "Attached: " + attachments.joinToString(", ") { it.name } else text
        runTurn(isResume = false, decisionType = "", message = text, userVisibleText = shown)
    }

    var initialSent by remember(chatId) { mutableStateOf(false) }
    LaunchedEffect(chatId, loading, initialMessage) {
        if (!loading && initialMessage != null && !initialSent) {
            initialSent = true
            runTurn(isResume = false, decisionType = "", message = initialMessage, userVisibleText = initialMessage)
            onInitialMessageConsumed()
        }
    }

    val filePicker = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri: Uri? ->
        if (uri == null) return@rememberLauncherForActivityResult
        scope.launch {
            uploading = true
            error = ""
            try {
                val (name, mime, bytes) = withContext(Dispatchers.IO) {
                    val resolver = context.contentResolver
                    var displayName = "upload"
                    resolver.query(uri, null, null, null, null)?.use { cursor ->
                        val idx = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME)
                        if (idx >= 0 && cursor.moveToFirst()) displayName = cursor.getString(idx) ?: displayName
                    }
                    val mimeType = resolver.getType(uri) ?: "application/octet-stream"
                    val data = resolver.openInputStream(uri)?.use { it.readBytes() } ?: ByteArray(0)
                    Triple(displayName, mimeType, data)
                }
                if (bytes.isEmpty()) throw ApiException(400, "empty", "That file is empty.")
                if (bytes.size > 12 * 1024 * 1024) throw ApiException(413, "large", "That file is larger than 12 MB. Choose a smaller file.")
                val uploaded = repo.uploadChatFile(chatId, name, mime, bytes)
                attachments += Attachment(uploaded.id, uploaded.name.ifBlank { name })
                notice = ""
            } catch (e: ApiException) {
                error = e.message
            } catch (e: Exception) {
                error = "Could not read that file. Try another one."
            } finally { uploading = false }
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .then(if (showHeader) Modifier.statusBarsPadding() else Modifier),
    ) {
        if (showHeader) {
            Row(
                modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 12.dp, top = 6.dp, bottom = 4.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                IconButton(onClick = onBack) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
                }
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        title,
                        style = MaterialTheme.typography.titleLarge,
                        maxLines = 1,
                        overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
                    )
                    Text(
                        if (pending != null) "Needs your OK" else "Flow agent",
                        style = MaterialTheme.typography.bodySmall,
                        color = if (pending != null) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }

        LazyColumn(
            state = listState,
            modifier = Modifier.weight(1f).fillMaxWidth(),
            contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 12.dp),
            verticalArrangement = Arrangement.spacedBy(10.dp),
        ) {
            if (loading) {
                item { SkeletonList(2) }
            }
            if (bubbles.isEmpty() && !loading) {
                item {
                    FlowCard {
                        Text("Ask Flow to do work", style = MaterialTheme.typography.titleMedium)
                        Spacer(Modifier.height(6.dp))
                        Text(
                            "Try: \"Run payroll for this month\", \"Show open bills\", \"What needs my attention today?\" or attach a receipt photo.",
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                        Spacer(Modifier.height(10.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            listOf(
                                "What needs my attention today?" to "Today",
                                "Show open bills" to "Bills",
                                "Draft this month's pay run" to "Payroll",
                            ).forEach { (prompt, label) ->
                                com.flow.mobile.ui.FlowSecondaryButton(
                                    text = label,
                                    onClick = { runTurn(false, "", prompt, prompt) },
                                    enabled = !sending,
                                )
                            }
                        }
                    }
                }
            }
            items(bubbles.size) { i -> ChatBubbleRow(bubbles[i]) }
            if (pending != null) {
                item {
                    val p = pending!!
                    FlowCard(
                        containerColor = MaterialTheme.colorScheme.primaryContainer,
                        modifier = Modifier.padding(vertical = 4.dp),
                    ) {
                        Text(
                            "FLOW NEEDS YOUR OK",
                            style = MaterialTheme.typography.labelSmall,
                            color = MaterialTheme.colorScheme.onPrimaryContainer,
                        )
                        Spacer(Modifier.height(8.dp))
                        Text(
                            p.description.ifBlank { "Flow wants to change something and needs your approval." },
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onPrimaryContainer,
                        )
                        if (!p.name.isNullOrBlank()) {
                            Spacer(Modifier.height(6.dp))
                            Text(
                                "Action: ${com.flow.mobile.ui.Formats.titleCase(p.name)}",
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onPrimaryContainer.copy(alpha = 0.8f),
                            )
                        }
                        val args: JsonObject? = p.args
                        if (args != null && args.isNotEmpty()) {
                            Spacer(Modifier.height(10.dp))
                            Box(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .clip(RoundedCornerShape(12.dp))
                                    .background(MaterialTheme.colorScheme.surface.copy(alpha = 0.7f))
                                    .padding(10.dp),
                            ) {
                                Text(
                                    PrettyJson.encodeToString(JsonElement.serializer(), args),
                                    style = MaterialTheme.typography.bodySmall.copy(
                                        fontFamily = androidx.compose.ui.text.font.FontFamily.Monospace,
                                        fontSize = 11.5.sp,
                                    ),
                                    color = MaterialTheme.colorScheme.onSurface,
                                )
                            }
                        }
                        Spacer(Modifier.height(12.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                            FlowSecondaryButton(
                                text = "Reject",
                                onClick = { runTurn(true, "reject", "Not approved from the phone.", null) },
                                enabled = !sending,
                                modifier = Modifier.weight(1f),
                            )
                            FlowButton(
                                text = if (sending) "Running…" else "Approve",
                                onClick = { runTurn(true, "approve", "", null) },
                                loading = sending,
                                modifier = Modifier.weight(1f),
                            )
                        }
                    }
                }
            }
            if (error.isNotBlank()) {
                item { ErrorBanner(error, onRetry = if (bubbles.isEmpty()) ({ load() }) else null) }
            }
        }

        // Composer
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .background(MaterialTheme.colorScheme.surface)
                .then(
                    if (showHeader) Modifier.navigationBarsPadding().imePadding()
                    else Modifier
                ),
        ) {
            Box(
                Modifier
                    .fillMaxWidth()
                    .height(1.dp)
                    .background(MaterialTheme.colorScheme.outlineVariant.copy(alpha = 0.6f)),
            )
            if (attachments.isNotEmpty() || uploading) {
                Row(
                    modifier = Modifier.fillMaxWidth().padding(start = 14.dp, end = 14.dp, top = 8.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    attachments.forEach { a ->
                        Row(
                            modifier = Modifier
                                .clip(RoundedCornerShape(999.dp))
                                .background(MaterialTheme.colorScheme.primaryContainer)
                                .padding(start = 10.dp, end = 2.dp, top = 2.dp, bottom = 2.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                a.name,
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onPrimaryContainer,
                                maxLines = 1,
                                overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
                                modifier = Modifier.widthIn(max = 170.dp),
                            )
                            IconButton(
                                onClick = { attachments.remove(a) },
                                modifier = Modifier.size(26.dp),
                            ) {
                                Icon(Icons.Rounded.Close, contentDescription = "Remove attachment", tint = MaterialTheme.colorScheme.onPrimaryContainer, modifier = Modifier.size(14.dp))
                            }
                        }
                    }
                    if (uploading) {
                        CircularProgressIndicator(modifier = Modifier.size(16.dp), strokeWidth = 2.dp)
                        Spacer(Modifier.width(6.dp))
                        Text("Uploading…", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
            Row(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 8.dp),
                verticalAlignment = Alignment.Bottom,
            ) {
                IconButton(
                    onClick = { if (!sending && !uploading) filePicker.launch("*/*") },
                    enabled = !sending && !uploading,
                    modifier = Modifier.size(44.dp),
                ) {
                    Icon(Icons.Rounded.AttachFile, contentDescription = "Attach a file", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                }
                OutlinedTextField(
                    value = input,
                    onValueChange = { input = it },
                    modifier = Modifier.weight(1f),
                    enabled = !sending,
                    placeholder = { Text("Ask Flow…", color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.7f)) },
                    maxLines = 4,
                    shape = RoundedCornerShape(22.dp),
                    textStyle = MaterialTheme.typography.bodyMedium,
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedBorderColor = MaterialTheme.colorScheme.primary,
                        unfocusedBorderColor = MaterialTheme.colorScheme.outlineVariant,
                        focusedContainerColor = MaterialTheme.colorScheme.surfaceContainer,
                        unfocusedContainerColor = MaterialTheme.colorScheme.surfaceContainer,
                        cursorColor = MaterialTheme.colorScheme.primary,
                    ),
                )
                Spacer(Modifier.width(8.dp))
                Box(
                    modifier = Modifier
                        .size(46.dp)
                        .clip(CircleShape)
                        .background(
                            if (sending || uploading || (input.isBlank() && attachments.isEmpty()))
                                MaterialTheme.colorScheme.onSurface.copy(alpha = 0.12f)
                            else MaterialTheme.colorScheme.primary,
                        ),
                    contentAlignment = Alignment.Center,
                ) {
                    if (sending) {
                        CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    } else {
                        IconButton(
                            onClick = { send() },
                            enabled = !uploading && (input.isNotBlank() || attachments.isNotEmpty()),
                            modifier = Modifier.size(46.dp),
                        ) {
                            Icon(
                                Icons.AutoMirrored.Rounded.Send,
                                contentDescription = "Send",
                                tint = if (input.isBlank() && attachments.isEmpty()) MaterialTheme.colorScheme.onSurfaceVariant
                                else MaterialTheme.colorScheme.onPrimary,
                                modifier = Modifier.size(20.dp),
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun ChatBubbleRow(b: Bubble) {
    val isUser = b.role == "user"
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = if (isUser) Arrangement.End else Arrangement.Start,
    ) {
        Box(
            modifier = Modifier
                .widthIn(max = 310.dp)
                .clip(
                    if (isUser) RoundedCornerShape(20.dp, 20.dp, 6.dp, 20.dp)
                    else RoundedCornerShape(20.dp, 20.dp, 20.dp, 6.dp),
                )
                .background(if (isUser) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.surface)
                .then(
                    if (isUser) Modifier
                    else Modifier.border(1.dp, MaterialTheme.colorScheme.outlineVariant, RoundedCornerShape(20.dp, 20.dp, 20.dp, 6.dp)),
                )
                .padding(horizontal = 14.dp, vertical = 10.dp),
        ) {
            Column {
                if (b.body.isNotEmpty()) {
                    Text(
                        b.body,
                        style = MaterialTheme.typography.bodyMedium,
                        color = if (isUser) MaterialTheme.colorScheme.onPrimary else MaterialTheme.colorScheme.onSurface,
                    )
                }
                if (b.streaming) {
                    Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(top = if (b.body.isEmpty()) 0.dp else 6.dp)) {
                        CircularProgressIndicator(modifier = Modifier.size(12.dp), strokeWidth = 1.5.dp)
                        Spacer(Modifier.width(6.dp))
                        Text("Flow is thinking…", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }
    }
}
