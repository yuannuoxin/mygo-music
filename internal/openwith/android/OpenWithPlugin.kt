package dev.mygo

import android.content.Intent
import android.net.Uri
import android.provider.OpenableColumns
import org.json.JSONObject
import java.io.File

// OpenWithPlugin makes the system list the app among those that open a song,
// and hands the song it opens it with to the app, which plays it.
class OpenWithPlugin : MyGoPlugin {
    init {
        PluginHost.onIntent = { intent -> take(intent) }
    }

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        reply.failure(PluginFailure("unsupported", "nothing to call"))
    }

    /** Hands over the song an Intent opens the app with, if it opens one. */
    private fun take(intent: Intent) {
        if (intent.action != Intent.ACTION_VIEW) return
        val data = intent.data ?: return
        val path = when (data.scheme) {
            "file" -> data.path
            "content" -> copy(data)
            else -> null
        } ?: return
        Go.send(Event.openURLs(listOf(Uri.fromFile(File(path)).toString())))
    }

    /**
     * Copies what the system handed over into the app's cache, by the name it
     * has: a content:// URI reads only through the system's resolver, and the
     * permission to read it is gone once the Intent is done.
     */
    private fun copy(u: Uri): String? {
        return try {
            val resolver = PluginHost.context.contentResolver
            val name = resolver.query(u, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
                if (c.moveToFirst()) c.getString(0) else null
            } ?: "song"
            val dir = File(PluginHost.context.cacheDir, "open-with").apply { mkdirs() }
            val f = File(dir, name.substringAfterLast('/'))
            resolver.openInputStream(u)?.use { i -> f.outputStream().use { o -> i.copyTo(o) } }
            f.absolutePath
        } catch (e: Exception) {
            null
        }
    }
}
