package com.flow.mobile.data

import android.content.Context
import android.content.SharedPreferences
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

/**
 * Secure session storage. Tokens live in an encrypted file keyed by the
 * Android Keystore. Small non-sensitive preferences (server address, theme,
 * cached snapshot) live in a plain file.
 */
class SessionStore(context: Context, private val json: Json) {

    private val app = context.applicationContext

    private val secure: SharedPreferences by lazy {
        val key = MasterKey.Builder(app)
            .setKeyScheme(MasterKey.KeyScheme.AES256_GCM)
            .build()
        EncryptedSharedPreferences.create(
            app,
            "flow_secure",
            key,
            EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
            EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM,
        )
    }

    private val prefs: SharedPreferences by lazy {
        app.getSharedPreferences("flow_prefs", Context.MODE_PRIVATE)
    }

    var serverUrl: String
        get() = prefs.getString(KEY_SERVER, "")?.takeIf { it.isNotBlank() } ?: DEFAULT_SERVER
        set(value) {
            prefs.edit().putString(KEY_SERVER, value.trim().trimEnd('/')).apply()
        }

    val token: String get() = secure.getString(KEY_TOKEN, "") ?: ""
    val refresh: String get() = secure.getString(KEY_REFRESH, "") ?: ""
    val tenantId: String get() = secure.getString(KEY_TENANT, "") ?: ""
    val userId: String get() = secure.getString(KEY_USER, "") ?: ""
    val email: String get() = secure.getString(KEY_EMAIL, "") ?: ""
    val role: String get() = secure.getString(KEY_ROLE, "") ?: ""

    val isSignedIn: Boolean get() = token.isNotBlank()

    fun saveAuth(out: AuthOut) {
        secure.edit()
            .putString(KEY_TOKEN, out.token)
            .putString(KEY_REFRESH, out.refresh)
            .putString(KEY_TENANT, out.tenant_id)
            .putString(KEY_USER, out.user_id)
            .putString(KEY_EMAIL, out.email)
            .putString(KEY_ROLE, out.role)
            .apply()
    }

    fun clearAuth() {
        secure.edit().clear().apply()
        cache(KEY_ME, "")
    }

    fun saveMe(me: MeOut) {
        cache(KEY_ME, json.encodeToString(me))
    }

    fun cachedMe(): MeOut? = readCache(KEY_ME, MeOut.serializer())

    fun cache(key: String, value: String) {
        prefs.edit().putString("cache_$key", value).apply()
    }

    fun cached(key: String): String? = prefs.getString("cache_$key", "")?.takeIf { it.isNotBlank() }

    fun clearCache() {
        val edit = prefs.edit()
        prefs.all.keys.filter { it.startsWith("cache_") }.forEach { edit.remove(it) }
        edit.apply()
    }

    private fun <T> readCache(key: String, serializer: kotlinx.serialization.KSerializer<T>): T? {
        val raw = cached(key) ?: return null
        return try { json.decodeFromString(serializer, raw) } catch (_: Exception) { null }
    }

    var themeMode: String
        get() = prefs.getString(KEY_THEME, "system") ?: "system"
        set(value) = prefs.edit().putString(KEY_THEME, value).apply()

    var lastSync: Long
        get() = prefs.getLong(KEY_LAST_SYNC, 0L)
        set(value) = prefs.edit().putLong(KEY_LAST_SYNC, value).apply()

    fun lastServerUsed(): String = prefs.getString(KEY_LAST_SERVER, "") ?: ""

    fun rememberServer(url: String) = prefs.edit().putString(KEY_LAST_SERVER, url).apply()

    fun updateTenant(tenantId: String, role: String, email: String) {
        secure.edit()
            .putString(KEY_TENANT, tenantId)
            .putString(KEY_ROLE, role)
            .putString(KEY_EMAIL, email)
            .apply()
    }

    companion object {
        private const val KEY_TOKEN = "token"
        private const val KEY_REFRESH = "refresh"
        private const val KEY_TENANT = "tenant"
        private const val KEY_USER = "user"
        private const val KEY_EMAIL = "email"
        private const val KEY_ROLE = "role"
        private const val KEY_SERVER = "server"
        private const val KEY_THEME = "theme"
        private const val KEY_LAST_SYNC = "last_sync"
        private const val KEY_LAST_SERVER = "last_server"
        private const val KEY_ME = "me"

        val DEFAULT_SERVER: String = com.flow.mobile.BuildConfig.API_BASE_URL
    }
}
