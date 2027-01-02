package com.xeem.mobile

import android.app.Application
import android.net.ConnectivityManager
import android.net.Network
import com.xeem.mobile.data.AppContainer
import com.google.firebase.FirebaseApp
import com.google.firebase.FirebaseOptions
import com.google.firebase.messaging.FirebaseMessaging
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch

class XeemApp : Application() {
    lateinit var container: AppContainer
        private set

    private val appScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    override fun onCreate() {
        super.onCreate()
        container = AppContainer(this)
        ensurePushChannel(this)
        initFirebase()
        if (container.session.isSignedIn) {
            appScope.launch {
                try {
                    val me = container.repository.me()
                    container.signedIn(me)
                } catch (_: Exception) { /* keep cached session; 401 expires it */ }
                if (!container.queue.state.value.isEmpty) {
                    container.repository.syncPunches()
                }
                registerPushToken()
            }
        }
        registerNetworkSync()
    }

    // Push is optional: it turns on only when the build was given Firebase
    // values (see build.gradle.kts). Without them the app works as before.
    private fun initFirebase() {
        if (BuildConfig.FIREBASE_PROJECT_ID.isEmpty() || BuildConfig.FIREBASE_APP_ID.isEmpty()) return
        try {
            if (FirebaseApp.getApps(this).isEmpty()) {
                val options = FirebaseOptions.Builder()
                    .setApiKey(BuildConfig.FIREBASE_API_KEY)
                    .setApplicationId(BuildConfig.FIREBASE_APP_ID)
                    .setProjectId(BuildConfig.FIREBASE_PROJECT_ID)
                    .setGcmSenderId(BuildConfig.FIREBASE_SENDER_ID)
                    .build()
                FirebaseApp.initializeApp(this, options)
            }
        } catch (_: Exception) { /* push stays off */ }
    }

    private fun registerPushToken() {
        if (BuildConfig.FIREBASE_PROJECT_ID.isEmpty()) return
        try {
            val pending = getSharedPreferences("xeem_push", MODE_PRIVATE).getString("pending_token", "")
            if (!pending.isNullOrBlank()) {
                appScope.launch {
                    try {
                        container.repository.registerDeviceToken(pending)
                        getSharedPreferences("xeem_push", MODE_PRIVATE).edit().remove("pending_token").apply()
                    } catch (_: Exception) { /* retry next start */ }
                }
            }
            FirebaseMessaging.getInstance().token.addOnCompleteListener { task ->
                val token = if (task.isSuccessful) task.result else null
                if (token.isNullOrBlank()) return@addOnCompleteListener
                appScope.launch {
                    try { container.repository.registerDeviceToken(token) } catch (_: Exception) { /* retry next start */ }
                }
            }
        } catch (_: Exception) { /* push stays off */ }
    }

    private fun registerNetworkSync() {
        try {
            val cm = getSystemService(ConnectivityManager::class.java) ?: return
            val callback = object : ConnectivityManager.NetworkCallback() {
                override fun onAvailable(network: Network) {
                    if (container.session.isSignedIn && !container.queue.state.value.isEmpty) {
                        appScope.launch { container.repository.syncPunches() }
                    }
                }
            }
            if (android.os.Build.VERSION.SDK_INT >= 24) {
                cm.registerDefaultNetworkCallback(callback)
            } else {
                cm.registerNetworkCallback(android.net.NetworkRequest.Builder().build(), callback)
            }
        } catch (_: Exception) { /* optional */ }
    }
}
