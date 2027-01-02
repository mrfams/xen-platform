package com.xeem.mobile.data

import android.content.Context
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow

sealed class SessionState {
    data object Loading : SessionState()
    data object LoggedOut : SessionState()
    data class SignedIn(val me: MeOut?) : SessionState()
}

/** Manual dependency graph. One instance lives for the whole process. */
class AppContainer(app: Context) {
    val session = SessionStore(app, XeemJson)
    val queue = PunchQueue(app, XeemJson)

    private val _sessionState = MutableStateFlow<SessionState>(
        if (session.isSignedIn) SessionState.SignedIn(session.cachedMe()) else SessionState.LoggedOut,
    )
    val sessionState: StateFlow<SessionState> = _sessionState

    val api: ApiClient = ApiClient(session) { expireSession() }
    val repository: XeemRepository = XeemRepository(api, session, queue)

    private val _themeMode = MutableStateFlow(session.themeMode)
    val themeMode: StateFlow<String> = _themeMode

    fun setThemeMode(mode: String) {
        session.themeMode = mode
        _themeMode.value = mode
    }

    fun expireSession() {
        session.clearAuth()
        session.clearCache()
        queue.clearAll()
        _sessionState.value = SessionState.LoggedOut
    }

    fun signedIn(me: MeOut?) {
        _sessionState.value = SessionState.SignedIn(me)
    }

    fun signedOut() {
        session.clearAuth()
        session.clearCache()
        queue.clearAll()
        _sessionState.value = SessionState.LoggedOut
    }

    fun refreshSessionState() {
        if (session.isSignedIn) {
            _sessionState.value = SessionState.SignedIn(session.cachedMe())
        } else {
            _sessionState.value = SessionState.LoggedOut
        }
    }
}
