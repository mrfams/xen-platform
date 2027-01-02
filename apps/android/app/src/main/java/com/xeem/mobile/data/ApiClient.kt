package com.xeem.mobile.data

import com.xeem.mobile.BuildConfig
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.IOException
import java.util.concurrent.TimeUnit

val XeemJson: Json = Json {
    ignoreUnknownKeys = true
    explicitNulls = false
    coerceInputValues = true
    isLenient = true
}

class ApiClient(
    private val session: SessionStore,
    private val onSessionExpired: () -> Unit,
) {
    private val refreshMutex = Mutex()

    private val client = OkHttpClient.Builder()
        .connectTimeout(15, TimeUnit.SECONDS)
        .readTimeout(45, TimeUnit.SECONDS)
        .writeTimeout(30, TimeUnit.SECONDS)
        .callTimeout(60, TimeUnit.SECONDS)
        .retryOnConnectionFailure(true)
        .build()

    private val sseClient = client.newBuilder()
        .readTimeout(0, TimeUnit.MILLISECONDS)
        .callTimeout(0, TimeUnit.MILLISECONDS)
        .build()

    val apiBase: String get() = session.serverUrl

    /**
     * Where the agent service lives. The default API address has its own agent
     * address. A server reached on port 8080 uses 8199. Any other server shares
     * its site and forwards agent paths.
     */
    val agentBase: String
        get() {
            val base = session.serverUrl.trimEnd('/')
            val url = base.toHttpUrlOrNull() ?: return base
            if (url.port == 8080) {
                return url.newBuilder().port(8199).build().toString().trimEnd('/')
            }
            if (base.equals(BuildConfig.API_BASE_URL.trimEnd('/'), ignoreCase = true) &&
                BuildConfig.AGENT_BASE_URL.isNotBlank()
            ) {
                return BuildConfig.AGENT_BASE_URL.trimEnd('/')
            }
            return base
        }

    private fun url(base: String, path: String): String = base.trimEnd('/') + path

    private fun authReq(url: String, method: String, body: RequestBody?): Request {
        val b = Request.Builder().url(url)
        val tok = session.token
        if (tok.isNotBlank()) b.header("Authorization", "Bearer $tok")
        if (body != null) b.method(method, body) else if (method != "GET") b.method(method, "{}".toRequestBody(JSON)) else b.get()
        return b.build()
    }

    private fun parseError(status: Int, raw: String): ApiException {
        val text = raw.trim()
        var message = ""
        var code = ""
        try {
            val obj = XeemJson.parseToJsonElement(text) as? JsonObject
            if (obj != null) {
                val err = obj["error"]
                if (err is JsonPrimitive) {
                    message = err.content
                } else if (err is JsonObject) {
                    message = err["message"]?.jsonPrimitive?.content ?: ""
                    code = err["code"]?.jsonPrimitive?.content ?: ""
                }
                if (message.isBlank()) message = obj["message"]?.jsonPrimitive?.content ?: ""
            }
        } catch (_: Exception) { /* not JSON */ }
        if (message.isBlank()) {
            message = when (status) {
                401 -> "Please sign in again."
                403 -> "You do not have permission to do that."
                404 -> "That was not found."
                409 -> "That changed already. Refresh and try again."
                413 -> "That file is too large."
                429 -> "Too many tries. Wait a moment and try again."
                in 500..599 -> "The server had a problem. Try again."
                else -> "Something went wrong. Try again."
            }
        }
        return ApiException(status, code, message)
    }

    private fun IOException.toApi(): ApiException =
        ApiException(0, "network", "Cannot reach the server. Check your connection and try again.")

    suspend fun request(
        method: String,
        path: String,
        body: String? = null,
        base: String = apiBase,
        authenticated: Boolean = true,
    ): String = withContext(Dispatchers.IO) {
        val rb: RequestBody? = when {
            body != null -> body.toRequestBody(JSON)
            method in setOf("POST", "PUT", "PATCH") -> "{}".toRequestBody(JSON)
            else -> null
        }
        var req = authReq(url(base, path), method, rb)
        if (!authenticated) {
            req = req.newBuilder().removeHeader("Authorization").build()
        }
        val first = try {
            client.newCall(req).execute()
        } catch (e: IOException) {
            throw e.toApi()
        }
        first.use { res ->
            if (res.code == 401 && authenticated && path != "/v1/auth/refresh") {
                val refreshed = tryRefresh()
                if (!refreshed) {
                    onSessionExpired()
                    throw parseError(401, res.body?.string() ?: "")
                }
                val retry = authReq(url(base, path), method, rb)
                val second = try {
                    client.newCall(retry).execute()
                } catch (e: IOException) {
                    throw e.toApi()
                }
                second.use { r2 ->
                    val text = r2.body?.string() ?: ""
                    if (!r2.isSuccessful) {
                        if (r2.code == 401) onSessionExpired()
                        throw parseError(r2.code, text)
                    }
                    return@withContext text
                }
            }
            val text = res.body?.string() ?: ""
            if (!res.isSuccessful) {
                if (res.code == 401) onSessionExpired()
                throw parseError(res.code, text)
            }
            text
        }
    }

    suspend fun <T> get(path: String, serializer: kotlinx.serialization.KSerializer<T>, base: String = apiBase): T {
        val raw = request("GET", path, base = base)
        return decode(raw, serializer)
    }

    suspend fun <T> post(
        path: String,
        body: String? = null,
        serializer: kotlinx.serialization.KSerializer<T>,
        base: String = apiBase,
        authenticated: Boolean = true,
    ): T {
        val raw = request("POST", path, body, base, authenticated)
        return decode(raw, serializer)
    }

    suspend fun postUnit(path: String, body: String? = null, base: String = apiBase, authenticated: Boolean = true) {
        request("POST", path, body, base, authenticated)
    }

    suspend fun <T> patch(path: String, body: String? = null, serializer: kotlinx.serialization.KSerializer<T>, base: String = apiBase, authenticated: Boolean = true): T {
        val raw = request("PATCH", path, body, base, authenticated)
        return decode(raw, serializer)
    }

    suspend fun deleteUnit(path: String, base: String = apiBase, authenticated: Boolean = true) {
        request("DELETE", path, null, base, authenticated)
    }

    private fun <T> decode(raw: String, serializer: kotlinx.serialization.KSerializer<T>): T {
        if (raw.isBlank() || raw.trim() == "null") {
            @Suppress("UNCHECKED_CAST")
            return Unit as T
        }
        return XeemJson.decodeFromString(serializer, raw)
    }

    suspend fun getRaw(path: String, base: String = apiBase): String = request("GET", path, base = base)

    private suspend fun tryRefresh(): Boolean = refreshMutex.withLock {
        val refreshToken = session.refresh
        if (refreshToken.isBlank()) return@withLock false
        val body = buildJsonObject { put("refresh", JsonPrimitive(refreshToken)) }.toString()
        val req = Request.Builder()
            .url(url(session.serverUrl, "/v1/auth/refresh"))
            .post(body.toRequestBody(JSON))
            .build()
        try {
            client.newCall(req).execute().use { res ->
                val text = res.body?.string() ?: ""
                if (!res.isSuccessful) return@withLock false
                val out = XeemJson.decodeFromString(AuthOut.serializer(), text)
                if (out.token.isBlank()) return@withLock false
                session.saveAuth(out)
                true
            }
        } catch (_: Exception) {
            false
        }
    }

    suspend fun downloadPdf(path: String): ByteArray = withContext(Dispatchers.IO) {
        suspend fun exec(): okhttp3.Response {
            val req = authReq(url(apiBase, path), "GET", null)
            return try { client.newCall(req).execute() } catch (e: IOException) { throw e.toApi() }
        }
        var res = exec()
        if (res.code == 401) {
            res.close()
            if (!tryRefresh()) {
                onSessionExpired()
                throw ApiException(401, "auth", "Please sign in again.")
            }
            res = exec()
        }
        res.use { r ->
            if (!r.isSuccessful) throw parseError(r.code, r.body?.string() ?: "")
            r.body?.bytes() ?: ByteArray(0)
        }
    }

    suspend fun uploadFile(path: String, fileName: String, mime: String, bytes: ByteArray, base: String = apiBase): String =
        withContext(Dispatchers.IO) {
            val part = MultipartBody.Part.createFormData(
                "file",
                fileName,
                bytes.toRequestBody((mime.ifBlank { "application/octet-stream" }).toMediaType()),
            )
            val reqBuilder = MultipartBody.Builder().setType(MultipartBody.FORM).addPart(part).build()
            val req = Request.Builder()
                .url(url(base, path))
                .header("Authorization", "Bearer ${session.token}")
                .post(reqBuilder)
                .build()
            try {
                client.newCall(req).execute().use { res ->
                    val text = res.body?.string() ?: ""
                    if (!res.isSuccessful) {
                        if (res.code == 401) onSessionExpired()
                        throw parseError(res.code, text)
                    }
                    text
                }
            } catch (e: IOException) {
                throw e.toApi()
            }
        }

    /** Stream one SSE turn. Blocks until the stream ends. */
    suspend fun stream(
        path: String,
        body: String,
        base: String = agentBase,
        onEvent: (event: String, data: String) -> Unit,
    ) = withContext(Dispatchers.IO) {
        val req = Request.Builder()
            .url(url(base, path))
            .header("Authorization", "Bearer ${session.token}")
            .header("Accept", "text/event-stream")
            .post(body.toRequestBody(JSON))
            .build()
        try {
            sseClient.newCall(req).execute().use { res ->
                if (!res.isSuccessful) {
                    val text = res.body?.string() ?: ""
                    throw parseError(res.code, text)
                }
                val source = res.body?.source() ?: throw ApiException(500, "empty", "The reply could not be read.")
                var event = ""
                val data = StringBuilder()
                while (!source.exhausted()) {
                    val line = source.readUtf8Line() ?: break
                    when {
                        line.startsWith("event:") -> event = line.removePrefix("event:").trim()
                        line.startsWith("data:") -> data.append(line.removePrefix("data:").trim())
                        line.isBlank() -> {
                            if (data.isNotEmpty()) {
                                val ev = event
                                val payload = data.toString()
                                withContext(Dispatchers.Main) { onEvent(ev, payload) }
                            }
                            event = ""
                            data.setLength(0)
                        }
                    }
                }
                if (data.isNotEmpty()) {
                    val ev = event
                    val payload = data.toString()
                    withContext(Dispatchers.Main) { onEvent(ev, payload) }
                }
            }
        } catch (e: IOException) {
            throw e.toApi()
        }
    }

    companion object {
        val JSON = "application/json; charset=utf-8".toMediaType()
    }
}
