package org.realit.desk.app

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.net.VpnService
import android.os.Build
import android.os.ParcelFileDescriptor
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch
import org.realit.desk.mobile.Mobile

// The tunnel: Desk's address and the server's DNS for the names .desk, the machines' range 100.64.0.0/10 only.
// The interface is made once the address is known (Mobile.login), then the tunnel runs on it (Mobile.startFD).
class DeskVpnService : VpnService() {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private var tunnel: ParcelFileDescriptor? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (intent?.action == ACTION_STOP) {
            stop()
            return START_NOT_STICKY
        }
        foreground()
        val code = intent?.getStringExtra(EXTRA_CODE).orEmpty()
        scope.launch { start(code) }
        return START_STICKY
    }

    private fun start(code: String) {
        state.value = State.Connecting
        val prefs = Prefs(this)
        try {
            var address = prefs.address
            var server = prefs.server
            if (code.isNotEmpty() || address.isEmpty()) {
                val reply = Mobile.login(filesDir.absolutePath, hostname(), code)
                address = reply.substringBefore(" ")
                server = reply.substringAfter(" ")
                prefs.address = address
                prefs.server = server
                prefs.linked = true
            }
            val fd = Builder()
                .setSession("Desk")
                .addAddress(address, 32)
                .addRoute("100.64.0.0", 10)
                .addDnsServer(server)
                .addSearchDomain("desk")
                .setMtu(1280)
                .establish() ?: throw IllegalStateException("Android refused the VPN")
            tunnel = fd
            Mobile.startFD(filesDir.absolutePath, hostname(), fd.detachFd().toLong())
            prefs.wanted = true
            state.value = State.Connected
        } catch (e: Exception) {
            if (Mobile.state() == "unlinked") {
                prefs.forget()
                Mobile.forget(filesDir.absolutePath)
            }
            state.value = State.Failed(e.message ?: "Connexion impossible")
            stopSelf()
        }
    }

    // The device's name in the network: its model, as a DNS label.
    private fun hostname() = Build.MODEL.lowercase().replace(Regex("[^a-z0-9-]+"), "-").trim('-').ifEmpty { "android" }

    private fun stop() {
        Mobile.stop()
        tunnel?.close()
        tunnel = null
        Prefs(this).wanted = false
        state.value = State.Disconnected
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    override fun onRevoke() = stop()

    private fun foreground() {
        val manager = getSystemService(NotificationManager::class.java)
        manager.createNotificationChannel(NotificationChannel("tunnel", "Tunnel", NotificationManager.IMPORTANCE_LOW))
        val notification = Notification.Builder(this, "tunnel")
            .setContentTitle("Desk")
            .setContentText("Vos machines sont joignables")
            .setSmallIcon(R.drawable.ic_notification)
            .build()
        if (Build.VERSION.SDK_INT >= 34) startForeground(1, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_SYSTEM_EXEMPTED)
        else startForeground(1, notification)
    }

    sealed interface State {
        data object Disconnected : State
        data object Connecting : State
        data object Connected : State
        data class Failed(val message: String) : State
    }

    companion object {
        const val ACTION_STOP = "stop"
        const val EXTRA_CODE = "code"
        val state = MutableStateFlow<State>(State.Disconnected)

        fun start(context: Context, code: String = "") =
            context.startForegroundService(Intent(context, DeskVpnService::class.java).putExtra(EXTRA_CODE, code))

        fun stop(context: Context) =
            context.startService(Intent(context, DeskVpnService::class.java).setAction(ACTION_STOP))
    }
}
