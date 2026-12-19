package com.flow.mobile

import android.app.Application
import android.net.ConnectivityManager
import android.net.Network
import com.flow.mobile.data.AppContainer
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.launch

class FlowApp : Application() {
    lateinit var container: AppContainer
        private set

    private val appScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    override fun onCreate() {
        super.onCreate()
        container = AppContainer(this)
        if (container.session.isSignedIn) {
            appScope.launch {
                try {
                    val me = container.repository.me()
                    container.signedIn(me)
                } catch (_: Exception) { /* keep cached session; 401 expires it */ }
                if (!container.queue.state.value.isEmpty) {
                    container.repository.syncPunches()
                }
            }
        }
        registerNetworkSync()
    }

    private fun registerNetworkSync() {
        try {
            val cm = getSystemService(ConnectivityManager::class.java) ?: return
            cm.registerDefaultNetworkCallback(object : ConnectivityManager.NetworkCallback() {
                override fun onAvailable(network: Network) {
                    if (container.session.isSignedIn && !container.queue.state.value.isEmpty) {
                        appScope.launch { container.repository.syncPunches() }
                    }
                }
            })
        } catch (_: Exception) { /* optional */ }
    }
}
