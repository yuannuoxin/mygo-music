package dev.mygo

import android.app.Activity
import android.content.Intent
import android.net.Uri
import android.os.Bundle
import android.provider.OpenableColumns
import android.provider.Settings
import org.json.JSONObject
import java.io.File

// OpenWithPlugin is the plugin the build registers, so that its Kotlin, the
// OpenAudioActivity below, is part of the app.
class OpenWithPlugin : MyGoPlugin {
    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        when (method) {
            "all-files-access" -> {
                openAllFilesAccess()
                reply.success(null)
            }
            else -> reply.failure(PluginFailure("unsupported", "no such method"))
        }
    }

    /**
     * Opens the system's page for the switch that lets the app read the
     * phone's folders: no app may ask for it, only the listener may allow it.
     */
    private fun openAllFilesAccess() {
        val ctx = PluginHost.activity ?: PluginHost.context
        val page = Intent(Settings.ACTION_MANAGE_APP_ALL_FILES_ACCESS_PERMISSION)
            .setData(Uri.parse("package:" + ctx.packageName))
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        try {
            ctx.startActivity(page)
        } catch (e: Exception) {
            ctx.startActivity(
                Intent(Settings.ACTION_MANAGE_ALL_FILES_ACCESS_PERMISSION)
                    .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            )
        }
    }
}

// OpenAudioActivity is what the system starts when the listener opens a song
// with the app: it takes the song into the cache, as a content:// URI reads
// only while the Intent that brought it is open, and opens the app on it.
class OpenAudioActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val data = intent?.data
        if (intent?.action != Intent.ACTION_VIEW || data == null) {
            finish()
            return
        }
        val path = when (data.scheme) {
            "file" -> data.path
            "content" -> copy(data)
            else -> null
        }
        if (path != null) {
            val link = Uri.parse("mygo-music://play").buildUpon()
                .appendQueryParameter("file", path)
                .build()
            startActivity(Intent(Intent.ACTION_VIEW, link).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
        }
        finish()
    }

    /** Copies the song into the app's cache, by the name it has. */
    private fun copy(u: Uri): String? {
        return try {
            val resolver = contentResolver
            val name = resolver.query(u, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
                if (c.moveToFirst()) c.getString(0) else null
            } ?: "song"
            val dir = File(cacheDir, "open-with").apply { mkdirs() }
            val f = File(dir, name.substringAfterLast('/'))
            resolver.openInputStream(u)?.use { i -> f.outputStream().use { o -> i.copyTo(o) } }
            f.absolutePath
        } catch (e: Exception) {
            null
        }
    }
}
