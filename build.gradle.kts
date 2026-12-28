buildscript { repositories { google(); maven("https://maven-central.storage-download.googleapis.com/maven2/"); mavenCentral() }; dependencies { classpath("org.jetbrains.kotlin:kotlin-gradle-plugin:2.4.21") } }
plugins { id("com.android.application") version "@AGP@" apply false }
