package com.flow.mobile.ui.chat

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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.Chat
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.Refresh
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
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.flow.mobile.data.AgentChat
import com.flow.mobile.data.AgentConfig
import com.flow.mobile.data.ApiException
import com.flow.mobile.data.AppContainer
import com.flow.mobile.ui.EmptyState
import com.flow.mobile.ui.ErrorBanner
import com.flow.mobile.ui.FlowButton
import com.flow.mobile.ui.FlowCard
import com.flow.mobile.ui.Formats
import com.flow.mobile.ui.PillTone
import com.flow.mobile.ui.SkeletonList
import com.flow.mobile.ui.StatusPill
import kotlinx.coroutines.launch

@Composable
fun ChatListScreen(app: AppContainer, onBack: () -> Unit, onOpenChat: (String) -> Unit) {
    val repo = app.repository
    val scope = rememberCoroutineScope()
    var chats by remember { mutableStateOf<List<AgentChat>>(emptyList()) }
    var config by remember { mutableStateOf<AgentConfig?>(null) }
    var loading by remember { mutableStateOf(true) }
    var creating by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf("") }

    fun load() {
        scope.launch {
            loading = true
            error = ""
            try {
                chats = repo.chats()
            } catch (e: ApiException) {
                error = e.message
            }
            try {
                config = repo.agentConfig()
            } catch (_: Exception) { /* optional */ }
            loading = false
        }
    }

    LaunchedEffect(Unit) { load() }

    fun startNew() {
        if (creating) return
        creating = true
        error = ""
        scope.launch {
            try {
                val c = repo.createChat()
                onOpenChat(c.id)
            } catch (e: ApiException) {
                error = e.message
            } finally { creating = false }
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .statusBarsPadding(),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 14.dp, top = 6.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            IconButton(onClick = onBack) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, contentDescription = "Back", tint = MaterialTheme.colorScheme.onBackground)
            }
            Column(modifier = Modifier.weight(1f)) {
                Text("Flow", style = MaterialTheme.typography.headlineLarge)
                Text(
                    "Your agent. It drafts, you approve.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                )
            }
            if (loading) CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp)
            IconButton(onClick = { load() }, enabled = !loading) {
                Icon(Icons.Rounded.Refresh, contentDescription = "Refresh", tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }

        LazyColumn(
            modifier = Modifier.weight(1f),
            contentPadding = PaddingValues(start = 20.dp, end = 20.dp, top = 10.dp, bottom = 28.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            if (error.isNotBlank()) item { ErrorBanner(error, onRetry = { load() }) }
            if (config != null && !config!!.anyReady) {
                item {
                    FlowCard(containerColor = MaterialTheme.colorScheme.surfaceContainer) {
                        Text("Chat is not switched on for this server yet", style = MaterialTheme.typography.titleSmall)
                        Spacer(Modifier.height(4.dp))
                        Text(
                            "You can open conversations and your messages are saved, but replies need an AI key on the server. Ask your admin to set one.",
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                        )
                    }
                }
            }
            item {
                FlowButton(
                    text = if (creating) "Starting…" else "New conversation",
                    onClick = { startNew() },
                    loading = creating,
                    icon = Icons.Rounded.Add,
                )
            }

            if (loading && chats.isEmpty()) {
                item { SkeletonList(3) }
            } else if (chats.isEmpty()) {
                item {
                    FlowCard {
                        EmptyState(
                            icon = Icons.Rounded.AutoAwesome,
                            title = "Ask Flow anything",
                            body = "Draft a pay run, check open bills, find a policy, or ask about your team. Flow shows its work and asks before it changes anything.",
                            actionLabel = if (!creating) "Start a conversation" else null,
                            onAction = { startNew() },
                        )
                    }
                }
            } else {
                items(chats.size) { i ->
                    val c = chats[i]
                    FlowCard(onClick = { onOpenChat(c.id) }) {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Box(
                                modifier = Modifier
                                    .size(42.dp)
                                    .clip(RoundedCornerShape(13.dp))
                                    .background(MaterialTheme.colorScheme.primaryContainer),
                                contentAlignment = Alignment.Center,
                            ) {
                                Icon(
                                    Icons.AutoMirrored.Rounded.Chat,
                                    contentDescription = null,
                                    tint = MaterialTheme.colorScheme.onPrimaryContainer,
                                    modifier = Modifier.size(20.dp),
                                )
                            }
                            Spacer(Modifier.width(12.dp))
                            Column(modifier = Modifier.weight(1f)) {
                                Text(
                                    c.title.ifBlank { "New conversation" },
                                    style = MaterialTheme.typography.titleSmall,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                                Spacer(Modifier.height(2.dp))
                                Text(
                                    "Updated ${Formats.relative(c.updated_at.ifBlank { c.created_at })}",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                                )
                            }
                            StatusPill(if (c.mode == "ask") "Ask" else if (c.mode == "autonomous") "Auto" else "Full", PillTone.Neutral)
                            Spacer(Modifier.width(4.dp))
                            Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(18.dp))
                        }
                    }
                }
            }
        }
    }
}
