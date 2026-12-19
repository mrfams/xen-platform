package com.flow.mobile.data

import android.content.Context
import android.content.SharedPreferences
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

@Serializable
data class PendingClockIn(
    val clientRef: String,
    val at: String,
    val note: String = "",
)

@Serializable
data class PendingClockOut(
    val targetRef: String,
    val at: String,
)

@Serializable
data class QueueState(
    val pendingIn: PendingClockIn? = null,
    val pendingOuts: List<PendingClockOut> = emptyList(),
    val lastError: String = "",
) {
    val count: Int get() = (if (pendingIn != null) 1 else 0) + pendingOuts.size
    val isEmpty: Boolean get() = count == 0
}

/**
 * Durable queue for clock punches made while offline. Nothing here is shown as
 * saved on the server until the API confirms it. Retries are safe because a
 * clock-in carries a client reference the server deduplicates.
 */
class PunchQueue(context: Context, private val json: Json) {

    private val prefs: SharedPreferences =
        context.applicationContext.getSharedPreferences("flow_punch_queue", Context.MODE_PRIVATE)

    private val _state = MutableStateFlow(load())
    val state: StateFlow<QueueState> = _state

    private fun load(): QueueState {
        val raw = prefs.getString(KEY, "") ?: ""
        if (raw.isBlank()) return QueueState()
        return try { json.decodeFromString(QueueState.serializer(), raw) } catch (_: Exception) { QueueState() }
    }

    private fun persist(next: QueueState) {
        prefs.edit().putString(KEY, json.encodeToString(QueueState.serializer(), next)).apply()
        _state.value = next
    }

    fun enqueueIn(clientRef: String, at: String, note: String = "") {
        val cur = _state.value
        persist(cur.copy(pendingIn = PendingClockIn(clientRef, at, note), lastError = ""))
    }

    fun enqueueOut(targetRef: String, at: String) {
        val cur = _state.value
        persist(cur.copy(pendingOuts = cur.pendingOuts + PendingClockOut(targetRef, at), lastError = ""))
    }

    fun setPendingIn(next: PendingClockIn?) {
        persist(_state.value.copy(pendingIn = next))
    }

    fun setPendingOuts(next: List<PendingClockOut>) {
        persist(_state.value.copy(pendingOuts = next))
    }

    fun setError(message: String) {
        persist(_state.value.copy(lastError = message))
    }

    fun clearError() {
        if (_state.value.lastError.isNotEmpty()) persist(_state.value.copy(lastError = ""))
    }

    fun clearAll() = persist(QueueState())

    fun localPunchRef(clientRef: String) = "local:$clientRef"

    companion object {
        private const val KEY = "queue_v1"
    }
}
