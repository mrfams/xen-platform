import java.util.Properties

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
    id("org.jetbrains.kotlin.plugin.serialization")
}

// Set by CI from the GitHub repository variables FLOW_API_URL and
// FLOW_AGENT_URL, or locally with -Pflow.apiBaseUrl=... / -Pflow.agentBaseUrl=...
val apiBaseUrl = (project.findProperty("flow.apiBaseUrl") as String?)?.takeIf { it.isNotBlank() } ?: "https://xen-flow-api.vercel.app"
val agentBaseUrl = (project.findProperty("flow.agentBaseUrl") as String?)?.takeIf { it.isNotBlank() } ?: "https://xen-flow-agent.vercel.app"
val webBaseUrl = (project.findProperty("flow.webBaseUrl") as String?)?.takeIf { it.isNotBlank() } ?: "https://app.flow.example"

android {
    namespace = "com.flow.mobile"
    compileSdk = 35

    defaultConfig {
        applicationId = "com.flow.mobile"
        minSdk = 23
        targetSdk = 35
        versionCode = 7
        versionName = "1.1.3"

        buildConfigField("String", "API_BASE_URL", "\"${apiBaseUrl.replace("\"", "")}\"")
        buildConfigField("String", "AGENT_BASE_URL", "\"${agentBaseUrl.replace("\"", "")}\"")
        buildConfigField("String", "WEB_BASE_URL", "\"${webBaseUrl.replace("\"", "")}\"")
        // Optional push (FCM). Pass -Pflow.firebaseApiKey=... -Pflow.firebaseAppId=...
        // -Pflow.firebaseProjectId=... -Pflow.firebaseSenderId=...; empty = push off.
        val fbApiKey = (project.findProperty("flow.firebaseApiKey") as String?) ?: ""
        val fbAppId = (project.findProperty("flow.firebaseAppId") as String?) ?: ""
        val fbProjectId = (project.findProperty("flow.firebaseProjectId") as String?) ?: ""
        val fbSenderId = (project.findProperty("flow.firebaseSenderId") as String?) ?: ""
        buildConfigField("String", "FIREBASE_API_KEY", "\"${fbApiKey.replace("\"", "")}\"")
        buildConfigField("String", "FIREBASE_APP_ID", "\"${fbAppId.replace("\"", "")}\"")
        buildConfigField("String", "FIREBASE_PROJECT_ID", "\"${fbProjectId.replace("\"", "")}\"")
        buildConfigField("String", "FIREBASE_SENDER_ID", "\"${fbSenderId.replace("\"", "")}\"")
    }

    signingConfigs {
        if (project.hasProperty("flow.release.storeFile")) {
            create("release") {
                storeFile = file(project.property("flow.release.storeFile") as String)
                storePassword = project.property("flow.release.storePassword") as String
                keyAlias = project.property("flow.release.keyAlias") as String
                keyPassword = project.property("flow.release.keyPassword") as String
            }
        }
    }

    buildTypes {
        debug {
            versionNameSuffix = "-dev"
            isMinifyEnabled = false
        }
        release {
            isMinifyEnabled = false
            isShrinkResources = false
            if (signingConfigs.findByName("release") != null) {
                signingConfig = signingConfigs.getByName("release")
            }
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
        isCoreLibraryDesugaringEnabled = true
    }
    kotlinOptions {
        jvmTarget = "17"
    }
    buildFeatures {
        compose = true
        buildConfig = true
    }
    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }
    testOptions {
        unitTests {
            all {
                it.jvmArgs("-Duser.language=en", "-Duser.country=US")
            }
        }
    }
}

dependencies {
    val composeBom = platform("androidx.compose:compose-bom:2024.12.01")
    implementation(composeBom)
    androidTestImplementation(composeBom)

    implementation("androidx.core:core-ktx:1.15.0")
    implementation("androidx.core:core-splashscreen:1.0.1")
    implementation("androidx.activity:activity-compose:1.9.3")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.7")
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.8.7")
    implementation("androidx.lifecycle:lifecycle-runtime-compose:2.8.7")
    implementation("androidx.navigation:navigation-compose:2.8.5")

    implementation("androidx.compose.ui:ui")
    implementation("androidx.compose.ui:ui-graphics")
    implementation("androidx.compose.ui:ui-tooling-preview")
    implementation("androidx.compose.foundation:foundation")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-extended")

    implementation("androidx.datastore:datastore-preferences:1.1.1")
    implementation("androidx.security:security-crypto:1.1.0-alpha06")

    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("com.google.firebase:firebase-messaging:24.1.0")
    implementation("org.jetbrains.kotlinx:kotlinx-serialization-json:1.7.3")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.9.0")

    coreLibraryDesugaring("com.android.tools:desugar_jdk_libs:2.1.3")

    debugImplementation("androidx.compose.ui:ui-tooling")
    testImplementation("junit:junit:4.13.2")
}
