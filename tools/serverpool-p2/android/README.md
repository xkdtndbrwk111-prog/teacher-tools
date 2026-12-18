# S25 isolated P2 Android service harness

This debug-only package `kr.hoja.serverpool.p2` owns an isolated candidate Go server process and separate app-private configuration. It does not start, stop, update or read the release package. The core is built from the Android serverpool candidate with `hoja_dev` and staged as a generated JNI library only; no binary, credential, signing key or production data is checked in. The service uses a connected-device foreground notification and a one-hour bounded partial wake lock to model the relevant lifecycle. The temporary configuration must be provisioned inside this app's private files with mode 0600 and removed after testing. An explicit ADB shell activity uses the privileged DUMP permission; the service itself is not exported.

It uses an isolated HOME, separate 28771/28772 ports, `-no-open` and an explicitly loopback `-rt-test-url`. No teacher configuration, student data, remote content installation, production credentials or Supabase connection is used. The host controller must be on the authorized Wi-Fi and separately authenticate the HMAC proof; ADB is for lifecycle and log collection only.

This is a test harness, not the existing classroom app or a release artifact. Foreground service or wake lock behavior does not by itself demonstrate production lifecycle, battery-only Doze or reboot behavior. No operational deployment.

## Reproduction

Build the candidate Android arm64 Go core separately with `-tags=hoja_dev -buildmode=pie`, then place it at the ignored `app/src/main/jniLibs/arm64-v8a/libhoja_server.so` path. With Android SDK 36, Java 17 and Gradle 8.11.1, run `gradle -p tools/serverpool-p2/android assembleDebug` from the teacher-tools root. Install the resulting debug APK as `kr.hoja.serverpool.p2` only. These are test artifacts; do not replace the release package or signing credentials.

Run `node tools/tournament-core/p2-android-service.mjs adb=/path/to/adb serial=SERIAL ip=PRIVATE_WIFI_IP out=/path/to/result.jsonl seconds=600`. The script generates an ephemeral key, writes it only to the debug app's private storage, drives lifecycle through ADB and performs HMAC over Wi-Fi. It stops only the test package and removes the temporary config. A separate `p2-android-monitor.mjs` takes explicit test app and test child PIDs and records their per-process CPU/RSS and battery temperature; match these PIDs to the test package before invoking it. CPU percentages are per one logical core and represent sampling-window averages, not instant peaks.
