plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}

// Version and signing from the release (the nx executor release-android-play sets them).
val env: (String) -> String? = { System.getenv(it) }

android {
    namespace = "org.realit.desk.app"
    compileSdk = 36

    defaultConfig {
        applicationId = "org.realit.desk"
        minSdk = 26
        targetSdk = 36
        versionCode = env("ANDROID_VERSION_CODE")?.toInt() ?: 1
        versionName = env("ANDROID_VERSION_NAME") ?: "0.0.0"
    }

    signingConfigs {
        create("release") {
            env("ANDROID_KEYSTORE")?.let {
                storeFile = file(it)
                storePassword = env("ANDROID_KEYSTORE_PASSWORD")
                keyAlias = env("ANDROID_KEY_ALIAS") ?: "upload"
                keyPassword = env("ANDROID_KEYSTORE_PASSWORD")
            }
        }
    }

    buildTypes {
        release {
            isMinifyEnabled = false
            if (env("ANDROID_KEYSTORE") != null) signingConfig = signingConfigs.getByName("release")
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
    buildFeatures { compose = true }
}

dependencies {
    implementation(files("libs/desk.aar"))
    implementation(platform("androidx.compose:compose-bom:2025.05.01"))
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.ui:ui")
    implementation("androidx.activity:activity-compose:1.10.1")
    implementation("androidx.lifecycle:lifecycle-runtime-compose:2.9.0")
}
