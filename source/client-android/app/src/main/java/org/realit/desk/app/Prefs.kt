package org.realit.desk.app

import android.content.Context

class Prefs(context: Context) {
    private val prefs = context.getSharedPreferences("desk", Context.MODE_PRIVATE)

    var linked: Boolean
        get() = prefs.getBoolean("linked", false)
        set(value) = prefs.edit().putBoolean("linked", value).apply()
    var wanted: Boolean
        get() = prefs.getBoolean("wanted", false)
        set(value) = prefs.edit().putBoolean("wanted", value).apply()
    var address: String
        get() = prefs.getString("address", "").orEmpty()
        set(value) = prefs.edit().putString("address", value).apply()
    var server: String
        get() = prefs.getString("server", "").orEmpty()
        set(value) = prefs.edit().putString("server", value).apply()

    fun forget() = prefs.edit().clear().apply()
}
