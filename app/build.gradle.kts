plugins { id("com.android.application") }
val gecko = "162.0.20261218144139"
android {
    namespace = "fr.foxcyan.mysurf"
    compileSdk { version = release(37) { minorApiLevel = 2 } }
    defaultConfig { applicationId = "fr.foxcyan.mysurf"; minSdk = 26; targetSdk = 36; versionCode = 101; versionName = "1.0.1" }
    buildFeatures { buildConfig = true }
    splits { abi { isEnable = true; reset(); include("arm64-v8a", "armeabi-v7a", "x86_64"); isUniversalApk = false } }
    buildTypes { release { isMinifyEnabled = false; isDebuggable = false } }
    packaging { jniLibs { useLegacyPackaging = true } }
    androidResources { noCompress += listOf("bin", "ja"); localeFilters += listOf("fr", "en") }
    testOptions { unitTests.isReturnDefaultValues = true }
    lint { checkReleaseBuilds = false; abortOnError = false }
    compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
}
dependencies {
    testImplementation("junit:junit:4.13.2")
    testImplementation("org.json:json:20250517")
    implementation("org.mozilla.geckoview:geckoview:$gecko")
    implementation("androidx.core:core:1.19.1")
    implementation("androidx.recyclerview:recyclerview:1.4.0")
    implementation("androidx.swiperefreshlayout:swiperefreshlayout:1.1.0")
}
