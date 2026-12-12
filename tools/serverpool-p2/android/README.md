# S25 isolated P2 Android service harness

This debug-only package `kr.hoja.serverpool.p2` owns an isolated candidate Go server process and separate app-private configuration. It does not start, stop, update or read the release package. The core is built from the Android serverpool candidate with `hoja_dev` and staged as a generated JNI library only; no binary, credential, signing key or production data is checked in. The service uses a connected-device foreground notification and a one-hour bounded partial wake lock to model the relevant lifecycle. The temporary configuration must be provisioned inside this app's private files with mode 0600 and removed after testing. An explicit ADB shell activity uses the privileged DUMP permission; the service itself is not exported.

It uses an isolated HOME, separate 28771/28772 ports, `-no-open` and an explicitly loopback `-rt-test-url`. No teacher configuration, student data, remote content installation, production credentials or Supabase connection is used. The host controller must be on the authorized Wi-Fi and separately authenticate the HMAC proof; ADB is for lifecycle and log collection only.

This is a test harness, not the existing classroom app or a release artifact. Foreground service or wake lock behavior does not by itself demonstrate production lifecycle, battery-only Doze or reboot behavior. No operational deployment.
