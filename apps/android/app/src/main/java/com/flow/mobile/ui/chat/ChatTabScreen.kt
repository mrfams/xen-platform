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
import androidx.compose.material.icons.automirrored.rounded.Send
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.MoreVert
import androidx.compose.material.icons.rounded.PushPin
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.ExposedDropdownMenuBox
import androidx.compose.material3.ExposedDropdownMenuDefaults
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
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.AgentChat
import com.flow.mobile.data.AppContainer
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.SkeletonList
import kotlinx.coroutines.launch

private const val PIN_PREFS = "flow_chat_pins"
private const val PIN_KEY = "pinned_ids"

private fun loadPinned(ctx: Context): MutableSet<String> {
    val raw = ctx.getSharedPreferences(PIN_PREFS, Context.MODE_PRIVATE).getString(PIN_KEY, "") ?: ""
    return raw.split(",").filter { it.isNotBlank() }.toMutableSet()
}

private fun savePinned(ctx: Context, ids: Set<String>) {
    ctx.getSharedPreferences(PIN_PREFS, Context.MODE_PRIVATE).edit().putString(PIN_KEY, ids.joinToString(",")).apply()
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

    fun sendNew() {
        val text = newInput.trim()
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
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 12.dp, top = 6.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            if (activeChatId != null) {
                IconButton(onClick = { activeChatId = null; pendingInitial = null }) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
                }
            }
            IconButton(onClick = { showSheet = true }) {
                Icon(Icons.AutoMirrored.Rounded.Chat, contentDescription = "Chats", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    activeChat?.title?.ifBlank { "Flow" } ?: "Flow",
                    style = MaterialTheme.typography.titleLarge,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    if (activeChat != null) (if (activeChat.mode == "ask") "Ask mode" else if (activeChat.mode == "autonomous") "Auto mode" else "Full mode")
                    else "Your agent",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (activeChat != null) {
                Box {
                    TextButton(onClick = { modeMenuOpen = true }) {
                        Text(activeChat.mode.replaceFirstChar { it.uppercase() })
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
            }
            if (loading) {
                androidx.compose.material3.CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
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
                        .padding(20.dp),
                    verticalArrangement = Arrangement.spacedBy(12.dp),
                ) {
                    if (error.isNotBlank()) ErrorBanner(error, onRetry = { load() })
                    FlowCard {
                        EmptyState(
                            icon = Icons.AutoMirrored.Rounded.Chat,
                            title = "Ask Flow anything",
                            body = "Draft a pay run, check open bills, find a policy, or ask about your team. Flow shows its work and asks before it changes anything.",
                        )
                    }
                    if (loading && chats.isEmpty()) {
                        SkeletonList(3)
                    } else if (chats.isNotEmpty()) {
                        Text("Recent", style = MaterialTheme.typography.titleSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        chats.take(5).forEach { c ->
                            FlowCard(onClick = { pendingInitial = null; activeChatId = c.id }) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Column(modifier = Modifier.weight(1f)) {
                                        Text(c.title.ifBlank { "New conversation" }, style = MaterialTheme.typography.titleSmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
                                        Text("Updated ${Formats.relative(c.updated_at.ifBlank { c.created_at })}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                    }
                                    Icon(Icons.AutoMirrored.Rounded.Chat, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(18.dp))
                                }
                            }
                        }
                    }
                }
                // Composer for a new conversation
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .background(MaterialTheme.colorScheme.surface),
                ) {
                    Box(
                        Modifier
                            .fillMaxWidth()
                            .height(1.dp)
                            .background(MaterialTheme.colorScheme.outlineVariant.copy(alpha = 0.6f)),
                    )
                    Row(
                        modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp),
                        verticalAlignment = Alignment.Bottom,
                    ) {
                        OutlinedTextField(
                            value = newInput,
                            onValueChange = { newInput = it },
                            modifier = Modifier.weight(1f),
                            enabled = !creating,
                            placeholder = { Text("Ask Flow\u2026", color = MaterialTheme.colorScheme.onSurfaceVariant.copy(alpha = 0.7f)) },
                            maxLines = 4,
                            shape = RoundedCornerShape(22.dp),
                            textStyle = MaterialTheme.typography.bodyMedium,
                        )
                        Spacer(Modifier.width(8.dp))
                        Box(
                            modifier = Modifier
                                .size(46.dp)
                                .clip(CircleShape)
                                .background(
                                    if (creating || newInput.isBlank())
                                        MaterialTheme.colorScheme.onSurface.copy(alpha = 0.12f)
                                    else MaterialTheme.colorScheme.primary,
                                ),
                            contentAlignment = Alignment.Center,
                        ) {
                            if (creating) {
                                androidx.compose.material3.CircularProgressIndicator(
                                    modifier = Modifier.size(18.dp),
                                    strokeWidth = 2.dp,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                            } else {
                                IconButton(
                                    onClick = { sendNew() },
                                    enabled = newInput.isNotBlank() && !creating,
                                    modifier = Modifier.size(46.dp),
                                ) {
                                    Icon(
                                        Icons.AutoMirrored.Rounded.Send,
                                        contentDescription = "Send",
                                        tint = if (newInput.isBlank()) MaterialTheme.colorScheme.onSurfaceVariant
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
    }

    if (showSheet) {
        ModalBottomSheet(onDismissRequest = { showSheet = false }, sheetState = sheetState) {
            Column(modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text("Chats", style = MaterialTheme.typography.titleLarge)
                    Spacer(Modifier.weight(1f))
                    IconButton(onClick = {
                        creating = true
                        scope.launch {
                            try {
                                val c = repo.createChat(mode = "ask")
                                chats = listOf(c) + chats.filter { it.id != c.id }
                                activeChatId = c.id
                                showSheet = false
                            } catch (e: Exception) {
                                error = e.message ?: "Could not start a chat."
                            } finally {
                                creating = false
                            }
                        }
                    }, enabled = !creating) {
                        Icon(Icons.Rounded.Add, contentDescription = "New chat")
                    }
                }
                OutlinedTextField(
                    value = searchQuery,
                    onValueChange = { searchQuery = it },
                    modifier = Modifier.fillMaxWidth().padding(vertical = 8.dp),
                    placeholder = { Text("Search chats") },
                    leadingIcon = { Icon(Icons.Rounded.Search, contentDescription = null) },
                    singleLine = true,
                )
                if (loading) {
                    SkeletonList(3)
                } else if (filtered.isEmpty()) {
                    Text("No chats found.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.padding(8.dp))
                } else {
                    LazyColumn(contentPadding = PaddingValues(bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                        if (pinnedChats.isNotEmpty()) {
                            item { Text("Pinned", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant) }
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
                            item { Text("Recent", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant) }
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
                OutlinedTextField(value = renameText, onValueChange = { renameText = it }, singleLine = true, modifier = Modifier.fillMaxWidth())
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
private fun ChatRow(
    chat: AgentChat,
    pinned: Boolean,
    onSelect: () -> Unit,
    onTogglePin: () -> Unit,
    onRename: () -> Unit,
    onDelete: () -> Unit,
) {
    var menuOpen by remember { mutableStateOf(false) }
    FlowCard(onClick = onSelect) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(modifier = Modifier.weight(1f)) {
                Text(chat.title.ifBlank { "New conversation" }, style = MaterialTheme.typography.titleSmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text("Updated ${Formats.relative(chat.updated_at.ifBlank { chat.created_at })}", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            IconButton(onClick = onTogglePin) {
                Icon(Icons.Rounded.PushPin, contentDescription = if (pinned) "Unpin" else "Pin", tint = if (pinned) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Box {
                IconButton(onClick = { menuOpen = true }) {
                    Icon(Icons.Rounded.MoreVert, contentDescription = "More", tint = MaterialTheme.colorScheme.onSurfaceVariant)
                }
                DropdownMenu(expanded = menuOpen, onDismissRequest = { menuOpen = false }) {
                    DropdownMenuItem(text = { Text("Rename") }, onClick = { menuOpen = false; onRename() }, leadingIcon = { Icon(Icons.Rounded.Edit, contentDescription = null) })
                    DropdownMenuItem(text = { Text("Delete") }, onClick = { menuOpen = false; onDelete() }, leadingIcon = { Icon(Icons.Rounded.Delete, contentDescription = null) })
                }
            }
        }
    }
}
