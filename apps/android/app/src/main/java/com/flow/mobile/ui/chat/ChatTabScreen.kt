package com.flow.mobile.ui.chat

import android.content.Context
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.Chat
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.Menu
import androidx.compose.material.icons.rounded.MoreVert
import androidx.compose.material.icons.rounded.PushPin
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.AgentChat
import com.flow.mobile.data.AppContainer
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.SkeletonList
import kotlinx.coroutines.launch

private const val PIN_PREFS = "flow_chat_pins"
private const val PIN_KEY = "pinned_ids"

private val SUGGESTIONS = listOf(
    "What needs my attention today?",
    "Show open bills",
    "Draft this month's pay run",
)

private fun loadPinned(ctx: Context): MutableSet<String> {
    val raw = ctx.getSharedPreferences(PIN_PREFS, Context.MODE_PRIVATE).getString(PIN_KEY, "") ?: ""
    return raw.split(",").filter { it.isNotBlank() }.toMutableSet()
}

private fun savePinned(ctx: Context, ids: Set<String>) {
    ctx.getSharedPreferences(PIN_PREFS, Context.MODE_PRIVATE).edit().putString(PIN_KEY, ids.joinToString(",")).apply()
}

private fun modeLabel(mode: String): String = when (mode.lowercase()) {
    "ask" -> "Ask"
    "autonomous" -> "Auto"
    "full" -> "Full"
    else -> mode.replaceFirstChar { it.uppercase() }.ifBlank { "Ask" }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ChatTabScreen(app: AppContainer, modifier: Modifier = Modifier) {
    val ctx = LocalContext.current
    val repo = app.repository
    val scope = rememberCoroutineScope()

    var chats by remember { mutableStateOf<List<AgentChat>>(emptyList()) }
    var loading by remember { mutableStateOf(true) }
    var creating by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }
    var activeChatId by remember { mutableStateOf<String?>(null) }
    var pendingInitial by remember { mutableStateOf<String?>(null) }
    var newInput by remember { mutableStateOf("") }
    var showSheet by remember { mutableStateOf(false) }
    var searchQuery by remember { mutableStateOf("") }
    var pinned by remember { mutableStateOf(loadPinned(ctx)) }
    var renamingId by remember { mutableStateOf<String?>(null) }
    var renameText by remember { mutableStateOf("") }
    var modeMenuOpen by remember { mutableStateOf(false) }

    val sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)

    fun load() {
        scope.launch {
            loading = true
            error = ""
            try {
                chats = repo.chats()
            } catch (e: Exception) {
                error = e.message ?: "Could not load chats."
            } finally {
                loading = false
            }
        }
    }

    LaunchedEffect(Unit) { load() }

    BackHandler(enabled = activeChatId != null) {
        activeChatId = null
        pendingInitial = null
    }

    fun sendNew(textArg: String? = null) {
        val text = (textArg ?: newInput).trim()
        if (text.isBlank() || creating) return
        creating = true
        error = ""
        scope.launch {
            try {
                val c = repo.createChat(mode = "ask")
                chats = listOf(c) + chats.filter { it.id != c.id }
                pendingInitial = text
                newInput = ""
                activeChatId = c.id
            } catch (e: Exception) {
                error = e.message ?: "Could not start a chat."
            } finally {
                creating = false
            }
        }
    }

    fun newChatFromSheet() {
        if (creating) return
        creating = true
        error = ""
        scope.launch {
            try {
                val c = repo.createChat(mode = "ask")
                chats = listOf(c) + chats.filter { it.id != c.id }
                pendingInitial = null
                activeChatId = c.id
                showSheet = false
            } catch (e: Exception) {
                error = e.message ?: "Could not start a chat."
            } finally {
                creating = false
            }
        }
    }

    val filtered = remember(chats, searchQuery) {
        if (searchQuery.isBlank()) chats else chats.filter {
            it.title.contains(searchQuery, ignoreCase = true)
        }
    }
    val pinnedChats = filtered.filter { pinned.contains(it.id) }
    val recentChats = filtered.filter { !pinned.contains(it.id) }

    val activeChat = chats.firstOrNull { it.id == activeChatId }

    Column(
        modifier = modifier
            .background(MaterialTheme.colorScheme.background)
            .statusBarsPadding()
            .imePadding(),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 6.dp, end = 8.dp, top = 4.dp, bottom = 2.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            if (activeChatId != null) {
                IconButton(onClick = { activeChatId = null; pendingInitial = null }) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
                }
            } else {
                IconButton(onClick = { showSheet = true }) {
                    Icon(Icons.Rounded.Menu, contentDescription = "Chats", tint = MaterialTheme.colorScheme.onBackground)
                }
            }
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    activeChat?.title?.ifBlank { "Flow" } ?: "Flow",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    if (activeChat != null) "${modeLabel(activeChat.mode)} mode" else "Your agent",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (activeChat != null) {
                Box {
                    TextButton(
                        onClick = { modeMenuOpen = true },
                        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 4.dp),
                    ) {
                        Text(modeLabel(activeChat.mode), style = MaterialTheme.typography.labelMedium)
                        Icon(Icons.Rounded.KeyboardArrowDown, contentDescription = null, modifier = Modifier.size(16.dp))
                    }
                    DropdownMenu(expanded = modeMenuOpen, onDismissRequest = { modeMenuOpen = false }) {
                        listOf("ask" to "Ask", "full" to "Full", "autonomous" to "Auto").forEach { (m, label) ->
                            DropdownMenuItem(
                                text = { Text(label) },
                                onClick = {
                                    modeMenuOpen = false
                                    scope.launch {
                                        try {
                                            val updated = repo.setChatMode(activeChat.id, m)
                                            chats = chats.map { if (it.id == updated.id) updated else it }
                                        } catch (_: Exception) { }
                                    }
                                },
                            )
                        }
                    }
                }
                IconButton(onClick = { showSheet = true }, modifier = Modifier.size(40.dp)) {
                    Icon(Icons.Rounded.Menu, contentDescription = "Chats", tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(20.dp))
                }
            }
            if (loading) {
                CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            }
        }

        if (activeChatId != null) {
            Box(modifier = Modifier.weight(1f)) {
                ChatConversationScreen(
                    app = app,
                    chatId = activeChatId!!,
                    onBack = { activeChatId = null; pendingInitial = null },
                    showHeader = false,
                    initialMessage = pendingInitial,
                    onInitialMessageConsumed = { pendingInitial = null },
                )
            }
        } else {
            Column(modifier = Modifier.weight(1f).fillMaxWidth()) {
                Column(
                    modifier = Modifier
                        .weight(1f)
                        .fillMaxWidth()
                        .verticalScroll(rememberScrollState())
                        .padding(horizontal = 20.dp, vertical = 8.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    if (error.isNotBlank()) ErrorBanner(error, onRetry = { load() })
                    Spacer(Modifier.height(20.dp))
                    Box(
                        modifier = Modifier
                            .size(56.dp)
                            .clip(CircleShape)
                            .background(MaterialTheme.colorScheme.primaryContainer),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(
                            Icons.AutoMirrored.Rounded.Chat,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.onPrimaryContainer,
                            modifier = Modifier.size(26.dp),
                        )
                    }
                    Spacer(Modifier.height(14.dp))
                    Text("How can I help?", style = MaterialTheme.typography.headlineSmall, textAlign = TextAlign.Center)
                    Spacer(Modifier.height(4.dp))
                    Text(
                        "Ask about your team, money, or policies. Flow asks before it changes anything.",
                        style = MaterialTheme.typography.bodyMedium,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        textAlign = TextAlign.Center,
                    )
                    Spacer(Modifier.height(18.dp))
                    Column(verticalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                        SUGGESTIONS.forEach { prompt ->
                            ChatSuggestionRow(
                                text = prompt,
                                enabled = !creating,
                                onClick = { sendNew(prompt) },
                            )
                        }
                    }
                    if (loading && chats.isEmpty()) {
                        Spacer(Modifier.height(18.dp))
                        SkeletonList(3)
                    } else if (chats.isNotEmpty()) {
                        Spacer(Modifier.height(18.dp))
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                "Recent chats",
                                style = MaterialTheme.typography.titleSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.weight(1f),
                            )
                            TextButton(
                                onClick = { showSheet = true },
                                contentPadding = PaddingValues(horizontal = 8.dp, vertical = 4.dp),
                            ) { Text("See all") }
                        }
                        chats.take(5).forEach { c ->
                            RecentChatRow(c) { pendingInitial = null; activeChatId = c.id }
                        }
                        Spacer(Modifier.height(8.dp))
                    }
                }
                ChatInputBar(
                    value = newInput,
                    onValueChange = { newInput = it },
                    onSend = { sendNew() },
                    sending = creating,
                    enabled = !creating,
                    placeholder = "Message Flow\u2026",
                    canSend = newInput.isNotBlank(),
                )
            }
        }
    }

    if (showSheet) {
        ModalBottomSheet(onDismissRequest = { showSheet = false }, sheetState = sheetState) {
            Column(modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp)) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Text("Chats", style = MaterialTheme.typography.headlineSmall, modifier = Modifier.weight(1f))
                    TextButton(
                        onClick = { newChatFromSheet() },
                        enabled = !creating,
                        contentPadding = PaddingValues(horizontal = 10.dp, vertical = 4.dp),
                    ) {
                        Icon(Icons.Rounded.Add, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(4.dp))
                        Text("New chat")
                    }
                }
                OutlinedTextField(
                    value = searchQuery,
                    onValueChange = { searchQuery = it },
                    modifier = Modifier.fillMaxWidth().padding(vertical = 8.dp),
                    placeholder = { Text("Search chats") },
                    leadingIcon = { Icon(Icons.Rounded.Search, contentDescription = null, modifier = Modifier.size(18.dp)) },
                    singleLine = true,
                    shape = RoundedCornerShape(14.dp),
                )
                if (loading) {
                    SkeletonList(3)
                } else if (filtered.isEmpty()) {
                    Text(
                        "No chats found.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                        modifier = Modifier.padding(horizontal = 10.dp, vertical = 8.dp),
                    )
                } else {
                    LazyColumn(
                        modifier = Modifier.fillMaxWidth(),
                        contentPadding = PaddingValues(bottom = 24.dp),
                        verticalArrangement = Arrangement.spacedBy(2.dp),
                    ) {
                        if (pinnedChats.isNotEmpty()) {
                            item { SheetSectionLabel("Pinned") }
                            items(pinnedChats, key = { it.id }) { c ->
                                ChatRow(
                                    chat = c,
                                    pinned = true,
                                    onSelect = { pendingInitial = null; activeChatId = c.id; showSheet = false },
                                    onTogglePin = {
                                        val newSet = pinned.toMutableSet()
                                        if (pinned.contains(c.id)) newSet.remove(c.id) else newSet.add(c.id)
                                        pinned = newSet
                                        savePinned(ctx, newSet)
                                    },
                                    onRename = { renamingId = c.id; renameText = c.title.ifBlank { "New conversation" } },
                                    onDelete = {
                                        scope.launch {
                                            try {
                                                repo.deleteChat(c.id)
                                                chats = chats.filter { it.id != c.id }
                                                if (activeChatId == c.id) activeChatId = null
                                            } catch (e: Exception) {
                                                error = e.message ?: "Could not delete chat."
                                            }
                                        }
                                    },
                                )
                            }
                        }
                        if (recentChats.isNotEmpty()) {
                            item { SheetSectionLabel("Recent") }
                            items(recentChats, key = { it.id }) { c ->
                                ChatRow(
                                    chat = c,
                                    pinned = false,
                                    onSelect = { pendingInitial = null; activeChatId = c.id; showSheet = false },
                                    onTogglePin = {
                                        val newSet = pinned.toMutableSet()
                                        if (pinned.contains(c.id)) newSet.remove(c.id) else newSet.add(c.id)
                                        pinned = newSet
                                        savePinned(ctx, newSet)
                                    },
                                    onRename = { renamingId = c.id; renameText = c.title.ifBlank { "New conversation" } },
                                    onDelete = {
                                        scope.launch {
                                            try {
                                                repo.deleteChat(c.id)
                                                chats = chats.filter { it.id != c.id }
                                                if (activeChatId == c.id) activeChatId = null
                                            } catch (e: Exception) {
                                                error = e.message ?: "Could not delete chat."
                                            }
                                        }
                                    },
                                )
                            }
                        }
                    }
                }
            }
        }
    }

    if (renamingId != null) {
        androidx.compose.material3.AlertDialog(
            onDismissRequest = { renamingId = null },
            title = { Text("Rename chat") },
            text = {
                OutlinedTextField(
                    value = renameText,
                    onValueChange = { renameText = it },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth(),
                    shape = RoundedCornerShape(14.dp),
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    val id = renamingId ?: return@TextButton
                    val title = renameText.trim().ifBlank { "New conversation" }
                    scope.launch {
                        try {
                            val updated = repo.renameChat(id, title)
                            chats = chats.map { if (it.id == updated.id) updated else it }
                        } catch (_: Exception) { }
                    }
                    renamingId = null
                }) { Text("Save") }
            },
            dismissButton = { TextButton(onClick = { renamingId = null }) { Text("Cancel") } },
        )
    }
}

@Composable
private fun SheetSectionLabel(text: String) {
    Text(
        text,
        style = MaterialTheme.typography.labelMedium,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(start = 10.dp, top = 8.dp, bottom = 2.dp),
    )
}

@Composable
private fun RecentChatRow(chat: AgentChat, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .clickable(onClick = onClick)
            .padding(horizontal = 8.dp, vertical = 11.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            chat.title.ifBlank { "New conversation" },
            style = MaterialTheme.typography.bodyMedium,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f),
        )
        Spacer(Modifier.width(10.dp))
        Text(
            Formats.relative(chat.updated_at.ifBlank { chat.created_at }),
            style = MaterialTheme.typography.labelSmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@Composable
private fun ChatRow(
    chat: AgentChat,
    pinned: Boolean,
    onSelect: () -> Unit,
    onTogglePin: () -> Unit,
    onRename: () -> Unit,
    onDelete: () -> Unit,
) {
    var menuOpen by remember { mutableStateOf(false) }
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .clickable(onClick = onSelect)
            .padding(start = 10.dp, end = 2.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (pinned) {
            Icon(
                Icons.Rounded.PushPin,
                contentDescription = "Pinned",
                tint = MaterialTheme.colorScheme.primary,
                modifier = Modifier.size(14.dp),
            )
            Spacer(Modifier.width(8.dp))
        }
        Text(
            chat.title.ifBlank { "New conversation" },
            style = MaterialTheme.typography.bodyMedium,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f),
        )
        Box {
            IconButton(onClick = { menuOpen = true }, modifier = Modifier.size(40.dp)) {
                Icon(
                    Icons.Rounded.MoreVert,
                    contentDescription = "More",
                    tint = MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.size(20.dp),
                )
            }
            DropdownMenu(expanded = menuOpen, onDismissRequest = { menuOpen = false }) {
                DropdownMenuItem(
                    text = { Text(if (pinned) "Unpin" else "Pin") },
                    onClick = { menuOpen = false; onTogglePin() },
                    leadingIcon = { Icon(Icons.Rounded.PushPin, contentDescription = null) },
                )
                DropdownMenuItem(
                    text = { Text("Rename") },
                    onClick = { menuOpen = false; onRename() },
                    leadingIcon = { Icon(Icons.Rounded.Edit, contentDescription = null) },
                )
                DropdownMenuItem(
                    text = { Text("Delete") },
                    onClick = { menuOpen = false; onDelete() },
                    leadingIcon = { Icon(Icons.Rounded.Delete, contentDescription = null) },
                )
            }
        }
    }
}
