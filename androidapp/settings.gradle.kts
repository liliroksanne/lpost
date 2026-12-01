// LPost Android Companion Settings (Android Studio Gradle Kotlin DSL)
// Owner: Liliana Roksanne Diaz Maldonado
// Modified: 2026-12-01

pluginManagement {
    repositories {
        google()
        mavenCentral()
        gradlePluginPortal()
    }
}

dependencyResolutionManagement {
    repositoriesMode.set(RepositoriesMode.FAIL_ON_PROJECT_REPOS)
    repositories {
        google()
        mavenCentral()
    }
}

rootProject.name = "LPostAndroid"
include(":app")
