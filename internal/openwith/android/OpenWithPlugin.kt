package dev.mygo

import android.Manifest
import android.app.Activity
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.database.Cursor
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.MediaStore
import android.provider.OpenableColumns
import android.provider.Settings
import org.json.JSONArray
import org.json.JSONObject
import java.io.File

// OpenWithPlugin makes the system list the app among those that open a song,
// and hands the songs the phone's media library knows to the app: they read
// as paths, although the folders that hold them do not.
class OpenWithPlugin : MyGoPlugin {
    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        when (method) {
            "all-files-access" -> {
                openAllFilesAccess()
                reply.success(null)
            }
            "scan-audio" -> AudioScan.start(reply)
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

/**
 * AudioScan answers what songs the phone's media library knows, which reads
 * with the permission that a dialog grants: the library indexes every song of
 * the phone, and its rows carry the path of each.
 */
object AudioScan {
    private var pending: PluginReply? = null

    /** The permission the phone's media library reads with. */
    fun permission(): String =
        if (Build.VERSION.SDK_INT >= 33) Manifest.permission.READ_MEDIA_AUDIO
        else Manifest.permission.READ_EXTERNAL_STORAGE

    fun granted(ctx: Context): Boolean =
        ctx.checkSelfPermission(permission()) == PackageManager.PERMISSION_GRANTED

    /** Starts the scan, asking for the permission first where it is missing. */
    fun start(reply: PluginReply) {
        val ctx = PluginHost.context
        pending = reply
        if (granted(ctx)) {
            answer(true)
            return
        }
        ctx.startActivity(
            Intent(ctx, AudioPermissionActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        )
    }

    /** Answers the pending scan: with the songs, or with what stopped it. */
    fun answer(granted: Boolean) {
        val reply = pending ?: return
        pending = null
        if (!granted) {
            reply.failure(PluginFailure("denied", "the phone did not allow reading its music"))
            return
        }
        try {
            reply.success(query())
        } catch (e: Exception) {
            reply.failure(PluginFailure("scan", e.message ?: "the scan failed"))
        }
    }

    /** query lists the songs of the phone's media library, by their path. */
    private fun query(): JSONObject {
        val paths = JSONArray()
        val projection = arrayOf(
            MediaStore.Audio.Media.DATA,
            MediaStore.Audio.Media.DISPLAY_NAME,
            MediaStore.Audio.Media.RELATIVE_PATH,
        )
        PluginHost.context.contentResolver.query(
            MediaStore.Audio.Media.EXTERNAL_CONTENT_URI,
            projection,
            MediaStore.Audio.Media.IS_MUSIC + " != 0",
            null,
            MediaStore.Audio.Media.DISPLAY_NAME,
        )?.use { c: Cursor ->
            val dataAt = c.getColumnIndex(MediaStore.Audio.Media.DATA)
            val nameAt = c.getColumnIndex(MediaStore.Audio.Media.DISPLAY_NAME)
            val relAt = c.getColumnIndex(MediaStore.Audio.Media.RELATIVE_PATH)
            while (c.moveToNext()) {
                val name = if (nameAt >= 0) c.getString(nameAt) else null
                val path = when {
                    dataAt >= 0 && !c.isNull(dataAt) -> c.getString(dataAt)
                    relAt >= 0 && !c.isNull(relAt) && name != null ->
                        "/storage/emulated/0/" + c.getString(relAt) + name
                    else -> null
                } ?: continue
                paths.put(path)
            }
        }
        return JSONObject().put("paths", paths)
    }
}

/** AudioPermissionActivity asks for the permission, and answers the scan. */
class AudioPermissionActivity : Activity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (AudioScan.granted(this)) {
            AudioScan.answer(true)
            finish()
            return
        }
        requestPermissions(arrayOf(AudioScan.permission()), request)
    }

    override fun onRequestPermissionsResult(
        requestCode: Int,
        permissions: Array<out String>,
        grantResults: IntArray,
    ) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode != request) return
        AudioScan.answer(grantResults.isNotEmpty() && grantResults[0] == PackageManager.PERMISSION_GRANTED)
        finish()
    }

    private companion object {
        const val request = 1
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
