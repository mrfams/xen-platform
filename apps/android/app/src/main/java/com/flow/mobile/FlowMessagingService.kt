package com.flow.mobile

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import com.google.firebase.messaging.FirebaseMessagingService
import com.google.firebase.messaging.RemoteMessage

// Push notifications for Flow on Android. The API sends FCM messages for
// in-app notifications (for example an approval waiting for you). Push is
// optional: when the build has no Firebase config, the app never gets a token
// and nothing is registered. The in-app list remains the source of truth.
class FlowMessagingService : FirebaseMessagingService() {

    override fun onMessageReceived(message: RemoteMessage) {
        val title = message.notification?.title ?: message.data["title"] ?: "Flow"
        val body = message.notification?.body ?: message.data["body"] ?: ""
        showNotification(applicationContext, title, body)
    }

    override fun onNewToken(token: String) {
        // Saved here so the next signed-in app start registers it. Tokens
        // rotate rarely and the API upserts by token.
        getSharedPreferences("flow_push", Context.MODE_PRIVATE).edit().putString("pending_token", token).apply()
    }
}

fun ensurePushChannel(context: Context) {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
        val mgr = context.getSystemService(NotificationManager::class.java) ?: return
        if (mgr.getNotificationChannel("flow_default") == null) {
            val channel = NotificationChannel(
                "flow_default",
                "Flow notifications",
                NotificationManager.IMPORTANCE_DEFAULT,
            ).apply { description = "Approvals, time and payroll notices" }
            mgr.createNotificationChannel(channel)
        }
    }
}

fun showNotification(context: Context, title: String, body: String) {
    ensurePushChannel(context)
    val open = Intent(context, MainActivity::class.java).apply {
        flags = Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
    }
    val pending = PendingIntent.getActivity(
        context,
        0,
        open,
        PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
    )
    val notif = NotificationCompat.Builder(context, "flow_default")
        .setSmallIcon(R.mipmap.ic_launcher)
        .setContentTitle(title)
        .setContentText(body)
        .setAutoCancel(true)
        .setContentIntent(pending)
        .build()
    try {
        NotificationManagerCompat.from(context).notify(System.currentTimeMillis().toInt(), notif)
    } catch (_: SecurityException) {
        // POST_NOTIFICATIONS was not granted. The in-app list still shows it.
    }
}
