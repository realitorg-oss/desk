package org.realit.desk.app

import android.app.Activity
import android.content.ClipData
import android.content.ClipboardManager
import android.content.Intent
import android.net.Uri
import android.net.VpnService
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.repeatOnLifecycle
import java.net.URL
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.realit.desk.mobile.Mobile

class MainActivity : ComponentActivity() {
    private var pending: (() -> Unit)? = null
    private val permission = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) {
        if (it.resultCode == Activity.RESULT_OK) pending?.invoke()
        pending = null
    }

    // Android asks once whether Desk may make a VPN; then the tunnel starts.
    private fun withVpn(action: () -> Unit) {
        val ask = VpnService.prepare(this)
        if (ask == null) action() else {
            pending = action
            permission.launch(ask)
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (Prefs(this).wanted && DeskVpnService.state.value == DeskVpnService.State.Disconnected) {
            withVpn { DeskVpnService.start(this) }
        }
        setContent {
            // Desk's colours, as on desk.real-it.org: navy, and the lamp for what is connected.
            MaterialTheme(colorScheme = lightColorScheme(primary = Color(0xFF2F4A6D), secondary = Color(0xFFF2C14E), onSecondary = Color(0xFF15202D))) {
                Surface(Modifier.fillMaxSize()) {
                    Desk(
                        link = { code -> withVpn { DeskVpnService.start(this, code) } },
                        connect = { withVpn { DeskVpnService.start(this) } },
                        disconnect = { DeskVpnService.stop(this) },
                        open = { startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(it))) },
                        copy = {
                            getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newPlainText("Desk", it))
                        },
                    )
                }
            }
        }
    }
}

data class Machine(val name: String, val address: String)

// The ports opened on the machine, from its /ports; empty when it does not answer.
fun portsOf(machine: Machine): List<Int> = runCatching {
    val connection = URL("http://${machine.address}/ports").openConnection().apply {
        connectTimeout = 3000
        readTimeout = 3000
    }
    val list = JSONArray(connection.getInputStream().bufferedReader().use { it.readText() })
    (0 until list.length()).map { list.getInt(it) }
}.getOrDefault(emptyList())

@Composable
fun Desk(link: (String) -> Unit, connect: () -> Unit, disconnect: () -> Unit, open: (String) -> Unit, copy: (String) -> Unit) {
    val state by DeskVpnService.state.collectAsStateWithLifecycle()
    var relinking by remember { mutableStateOf(false) }
    val prefs = Prefs(androidx.compose.ui.platform.LocalContext.current)
    val linked = prefs.linked && state !is DeskVpnService.State.Failed || state == DeskVpnService.State.Connected
    if (!linked || relinking) {
        LinkScreen(state, onLink = { relinking = false; link(it) })
        return
    }
    var machines by remember { mutableStateOf(listOf<Machine>()) }
    LaunchedEffect(state) {
        machines = if (state == DeskVpnService.State.Connected) withContext(Dispatchers.IO) {
            runCatching {
                val list = JSONArray(Mobile.exits())
                (0 until list.length()).map { list.getJSONObject(it).let { m -> Machine(m.getString("name"), m.getString("address")) } }
            }.getOrDefault(emptyList())
        } else emptyList()
    }
    // Every 5 seconds while the screen is shown: a development server started on a machine appears, a stopped one goes.
    var ports by remember { mutableStateOf(mapOf<String, List<Int>>()) }
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    LaunchedEffect(machines) {
        lifecycle.repeatOnLifecycle(Lifecycle.State.RESUMED) {
            while (true) {
                ports = withContext(Dispatchers.IO) { machines.associate { it.address to portsOf(it) } }
                delay(5000)
            }
        }
    }
    LazyColumn(Modifier.fillMaxSize().safeDrawingPadding().padding(20.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        item {
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text("Desk", style = MaterialTheme.typography.headlineMedium)
                    Row(verticalAlignment = Alignment.CenterVertically) {
                    // The lamp is on: connected, as on desk.real-it.org.
                    Box(
                        Modifier.padding(end = 6.dp).size(8.dp).background(
                            if (state == DeskVpnService.State.Connected) MaterialTheme.colorScheme.secondary else Color(0x803C4858),
                            CircleShape,
                        ),
                    )
                    Text(
                        when (state) {
                            DeskVpnService.State.Connected -> "Connecté"
                            DeskVpnService.State.Connecting -> "Connexion…"
                            DeskVpnService.State.Disconnected -> "Déconnecté"
                            is DeskVpnService.State.Failed -> (state as DeskVpnService.State.Failed).message
                        },
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                    }
                }
                Switch(
                    checked = state == DeskVpnService.State.Connected || state == DeskVpnService.State.Connecting,
                    onCheckedChange = { if (it) connect() else disconnect() },
                )
            }
        }
        items(machines) { machine ->
            Card(Modifier.fillMaxWidth()) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(machine.address, style = MaterialTheme.typography.titleMedium)
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        OutlinedButton(onClick = { open("https://${machine.address}") }) { Text("Ouvrir") }
                        OutlinedButton(onClick = { copy("mosh -p 60000:60010 utilisateur@${machine.address}") }) { Text("Copier mosh") }
                    }
                    ports[machine.address].orEmpty().forEach { port ->
                        TextButton(onClick = { open("http://${machine.address}:$port") }) { Text("Port $port") }
                    }
                    Text(
                        "Bureau à distance : dans Windows App, ajoutez le PC ${machine.address}.",
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                    )
                }
            }
        }
        item {
            TextButton(onClick = { relinking = true }) { Text("Relier avec un nouveau code") }
        }
    }
}

@Composable
fun LinkScreen(state: DeskVpnService.State, onLink: (String) -> Unit) {
    var code by remember { mutableStateOf("") }
    Column(
        Modifier.fillMaxSize().safeDrawingPadding().padding(24.dp),
        verticalArrangement = Arrangement.Center,
    ) {
        Text("Relier cet appareil", style = MaterialTheme.typography.headlineMedium)
        Spacer(Modifier.padding(6.dp))
        Text("Collez le code de liaison de votre réseau.", color = MaterialTheme.colorScheme.onSurfaceVariant)
        Spacer(Modifier.padding(10.dp))
        OutlinedTextField(code, { code = it }, Modifier.fillMaxWidth(), label = { Text("Code de liaison") }, minLines = 2)
        if (state is DeskVpnService.State.Failed) {
            Text(state.message, color = MaterialTheme.colorScheme.error, modifier = Modifier.padding(top = 8.dp))
        }
        Spacer(Modifier.padding(10.dp))
        Button(onClick = { onLink(code.trim()) }, enabled = code.isNotBlank() && state != DeskVpnService.State.Connecting, modifier = Modifier.fillMaxWidth()) {
            Text(if (state == DeskVpnService.State.Connecting) "Connexion…" else "Relier")
        }
    }
}
