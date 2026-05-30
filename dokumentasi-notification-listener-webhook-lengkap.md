# Dokumentasi Lengkap Notification Listener Android + Webhook QRIS

Dokumentasi ini menjelaskan cara membuat, membuild, menginstal, mengonfigurasi, dan mengoperasikan sistem **Android Notification Listener** yang menangkap notifikasi dari aplikasi tertentu, lalu mengirim detail notifikasi ke webhook server.

Contoh implementasi pada dokumentasi ini menggunakan aplikasi merchant dengan package:

```text
com.gojek.resto
```

Webhook default:

```text
http://192.168.18.102:8080/wehbook/notifikasi
```

> Catatan: endpoint `wehbook` mengikuti URL yang sudah digunakan sebelumnya. Server juga menyediakan alias `/webhook/notifikasi`.

---

## 1. Tujuan Sistem

Sistem ini dibuat untuk:

1. Membaca notifikasi dari aplikasi Android tertentu.
2. Memfilter notifikasi berdasarkan nama package aplikasi.
3. Mengambil detail notifikasi seperti judul, isi, big text, text lines, notification key, dan waktu.
4. Mengirim data notifikasi ke server webhook.
5. Memproses notifikasi pembayaran QRIS.
6. Mengambil nominal pembayaran dan ID transaksi dari teks notifikasi.
7. Menyimpan data transaksi ke log atau database.
8. Memudahkan pengecekan transaksi masuk dari server.

---

## 2. Alur Kerja Sistem

```text
Aplikasi Merchant di Android
        |
        | Notifikasi masuk
        v
Notification Listener App
        |
        | Filter package target
        | Ambil title, text, big_text, text_lines
        v
HTTP POST ke Webhook Server
        |
        | Parsing nominal dan ID transaksi
        v
Simpan ke:
- notifications.log
- transactions.log
- SQLite database, jika digunakan
```

---

## 3. Komponen Sistem

### 3.1 Android Notification Listener App

Fungsi utama:

- Membaca notifikasi Android.
- Memfilter notifikasi dari package tertentu.
- Mengirim data ke webhook.
- Konfigurasi dinamis dari UI:
  - Webhook URL
  - Target package

### 3.2 Webhook Server

Fungsi utama:

- Menerima request POST dari Android.
- Menyimpan raw notification.
- Parsing nominal transaksi.
- Parsing ID transaksi.
- Menyimpan transaksi valid.
- Menyediakan endpoint monitoring.

### 3.3 Database Opsional

Untuk transaksi yang sudah banyak, disarankan menggunakan SQLite atau PostgreSQL.

---

## 4. Persiapan Server Build Android

Contoh OS:

```text
Debian 12 / Ubuntu Server
```

Install kebutuhan dasar:

```bash
apt update
apt install -y openjdk-17-jdk unzip wget git curl adb
```

Cek Java:

```bash
java -version
```

Pastikan Java 17 terpasang.

---

## 5. Install Gradle 8.10.2

Hapus Gradle lama dari apt jika ada:

```bash
apt remove -y gradle
apt autoremove -y
```

Install Gradle manual:

```bash
cd /tmp
rm -rf gradle-8.10.2 gradle-8.10.2-bin.zip

wget https://services.gradle.org/distributions/gradle-8.10.2-bin.zip
unzip gradle-8.10.2-bin.zip
mv gradle-8.10.2 /opt/gradle-8.10.2

ln -sf /opt/gradle-8.10.2/bin/gradle /usr/local/bin/gradle

hash -r
which gradle
gradle -v
```

Output yang benar:

```text
Gradle 8.10.2
```

---

## 6. Install Android SDK Command Line Tools

Buat folder SDK:

```bash
mkdir -p /opt/android-sdk/cmdline-tools
cd /tmp
```

Download command line tools:

```bash
wget https://dl.google.com/android/repository/commandlinetools-linux-11076708_latest.zip -O commandlinetools.zip
unzip commandlinetools.zip
```

Pindahkan ke struktur yang benar:

```bash
rm -rf /opt/android-sdk/cmdline-tools/latest
mkdir -p /opt/android-sdk/cmdline-tools/latest
mv cmdline-tools/* /opt/android-sdk/cmdline-tools/latest/
```

Set environment:

```bash
cat >> ~/.bashrc <<'EOS'

export ANDROID_HOME=/opt/android-sdk
export ANDROID_SDK_ROOT=/opt/android-sdk
export PATH=$PATH:$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/platform-tools
EOS

source ~/.bashrc
```

Cek:

```bash
which sdkmanager
echo $ANDROID_HOME
```

Terima lisensi:

```bash
yes | sdkmanager --licenses
```

Install SDK:

```bash
sdkmanager "platform-tools" "platforms;android-35" "build-tools;35.0.0"
```

Cek:

```bash
ls /opt/android-sdk/platforms/
ls /opt/android-sdk/build-tools/
```

---

## 7. Struktur Project Android

Buat project:

```bash
mkdir -p ~/NotificationListenerApp
cd ~/NotificationListenerApp
mkdir -p app/src/main/java/com/example/notiflistener
mkdir -p app/src/main/res/values
```

Struktur akhir:

```text
NotificationListenerApp/
├── settings.gradle
├── build.gradle
├── gradle.properties
├── local.properties
└── app/
    ├── build.gradle
    └── src/main/
        ├── AndroidManifest.xml
        ├── res/values/styles.xml
        └── java/com/example/notiflistener/
            ├── AppConfig.kt
            ├── MainActivity.kt
            ├── MyNotificationListener.kt
            ├── NotificationPayload.kt
            └── WebhookClient.kt
```

---

## 8. File Project Android

### 8.1 settings.gradle

```bash
cat > settings.gradle <<'EOS'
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

rootProject.name = "NotificationListenerApp"
include ':app'
EOS
```

### 8.2 build.gradle Root

```bash
cat > build.gradle <<'EOS'
plugins {
    id 'com.android.application' version '8.6.1' apply false
    id 'org.jetbrains.kotlin.android' version '2.0.20' apply false
}
EOS
```

### 8.3 gradle.properties

```bash
cat > gradle.properties <<'EOS'
android.useAndroidX=true
android.enableJetifier=true
org.gradle.jvmargs=-Xmx2048m -Dfile.encoding=UTF-8
EOS
```

### 8.4 local.properties

```bash
echo "sdk.dir=/opt/android-sdk" > local.properties
```

### 8.5 app/build.gradle

```bash
cat > app/build.gradle <<'EOS'
plugins {
    id 'com.android.application'
    id 'org.jetbrains.kotlin.android'
}

android {
    namespace 'com.example.notiflistener'
    compileSdk 35

    defaultConfig {
        applicationId "com.example.notiflistener"
        minSdk 23
        targetSdk 35
        versionCode 3
        versionName "1.2"
    }

    compileOptions {
        sourceCompatibility JavaVersion.VERSION_17
        targetCompatibility JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = '17'
    }
}

dependencies {
    implementation "com.squareup.okhttp3:okhttp:4.12.0"
}
EOS
```

### 8.6 AndroidManifest.xml

```bash
cat > app/src/main/AndroidManifest.xml <<'EOS'
<manifest xmlns:android="http://schemas.android.com/apk/res/android">

    <uses-permission android:name="android.permission.INTERNET" />

    <application
        android:theme="@style/AppTheme"
        android:label="Notification Listener"
        android:allowBackup="false"
        android:supportsRtl="true"
        android:usesCleartextTraffic="true">

        <activity
            android:name=".MainActivity"
            android:exported="true">

            <intent-filter>
                <action android:name="android.intent.action.MAIN" />
                <category android:name="android.intent.category.LAUNCHER" />
            </intent-filter>

        </activity>

        <service
            android:name=".MyNotificationListener"
            android:label="Notification Webhook Listener"
            android:permission="android.permission.BIND_NOTIFICATION_LISTENER_SERVICE"
            android:exported="true">

            <intent-filter>
                <action android:name="android.service.notification.NotificationListenerService" />
            </intent-filter>

        </service>

    </application>

</manifest>
EOS
```

### 8.7 styles.xml

```bash
cat > app/src/main/res/values/styles.xml <<'EOS'
<resources>
    <style name="AppTheme" parent="android:style/Theme.Material.Light.NoActionBar">
        <item name="android:windowLightStatusBar">true</item>
    </style>
</resources>
EOS
```

---

## 9. Script Android Dinamis Tanpa Header

### 9.1 AppConfig.kt

```bash
cat > app/src/main/java/com/example/notiflistener/AppConfig.kt <<'EOS'
package com.example.notiflistener

import android.content.Context

object AppConfig {
    private const val PREF_NAME = "notif_listener_config"

    private const val KEY_WEBHOOK_URL = "webhook_url"
    private const val KEY_TARGET_PACKAGE = "target_package"

    const val DEFAULT_WEBHOOK_URL = "http://192.168.18.102:8080/wehbook/notifikasi"
    const val DEFAULT_TARGET_PACKAGE = "com.gojek.resto"

    fun save(
        context: Context,
        webhookUrl: String,
        targetPackage: String
    ) {
        val prefs = context.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)

        prefs.edit()
            .putString(KEY_WEBHOOK_URL, webhookUrl.trim())
            .putString(KEY_TARGET_PACKAGE, targetPackage.trim())
            .apply()
    }

    fun getWebhookUrl(context: Context): String {
        val prefs = context.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)
        return prefs.getString(KEY_WEBHOOK_URL, DEFAULT_WEBHOOK_URL) ?: DEFAULT_WEBHOOK_URL
    }

    fun getTargetPackage(context: Context): String {
        val prefs = context.getSharedPreferences(PREF_NAME, Context.MODE_PRIVATE)
        return prefs.getString(KEY_TARGET_PACKAGE, DEFAULT_TARGET_PACKAGE) ?: DEFAULT_TARGET_PACKAGE
    }
}
EOS
```

### 9.2 MainActivity.kt

```bash
cat > app/src/main/java/com/example/notiflistener/MainActivity.kt <<'EOS'
package com.example.notiflistener

import android.app.Activity
import android.content.Intent
import android.graphics.Typeface
import android.os.Bundle
import android.provider.Settings
import android.widget.Button
import android.widget.EditText
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import android.widget.Toast

class MainActivity : Activity() {

    private lateinit var webhookInput: EditText
    private lateinit var packageInput: EditText
    private lateinit var statusText: TextView

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)

        val title = TextView(this).apply {
            text = "Notification Webhook Listener"
            textSize = 22f
            typeface = Typeface.DEFAULT_BOLD
            setPadding(0, 0, 0, 24)
        }

        val webhookLabel = TextView(this).apply {
            text = "Webhook URL"
            textSize = 14f
            typeface = Typeface.DEFAULT_BOLD
        }

        webhookInput = EditText(this).apply {
            hint = "http://192.168.18.102:8080/wehbook/notifikasi"
            setText(AppConfig.getWebhookUrl(this@MainActivity))
            setSingleLine(true)
        }

        val packageLabel = TextView(this).apply {
            text = "Target Package"
            textSize = 14f
            typeface = Typeface.DEFAULT_BOLD
            setPadding(0, 24, 0, 0)
        }

        packageInput = EditText(this).apply {
            hint = "com.gojek.resto"
            setText(AppConfig.getTargetPackage(this@MainActivity))
            setSingleLine(true)
        }

        val saveButton = Button(this).apply {
            text = "Simpan Konfigurasi"
            setOnClickListener {
                saveConfig()
            }
        }

        val accessButton = Button(this).apply {
            text = "Buka Notification Access"
            setOnClickListener {
                startActivity(Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS))
            }
        }

        statusText = TextView(this).apply {
            text = buildStatusText()
            textSize = 13f
            setPadding(0, 24, 0, 0)
        }

        val layout = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(32, 32, 32, 32)

            addView(title)
            addView(webhookLabel)
            addView(webhookInput)
            addView(packageLabel)
            addView(packageInput)
            addView(saveButton)
            addView(accessButton)
            addView(statusText)
        }

        val scrollView = ScrollView(this).apply {
            addView(layout)
        }

        setContentView(scrollView)
    }

    private fun saveConfig() {
        val webhookUrl = webhookInput.text.toString().trim()
        val targetPackage = packageInput.text.toString().trim()

        if (!webhookUrl.startsWith("http://") && !webhookUrl.startsWith("https://")) {
            Toast.makeText(this, "Webhook URL harus diawali http:// atau https://", Toast.LENGTH_LONG).show()
            return
        }

        if (targetPackage.isBlank()) {
            Toast.makeText(this, "Target package tidak boleh kosong", Toast.LENGTH_LONG).show()
            return
        }

        AppConfig.save(
            context = this,
            webhookUrl = webhookUrl,
            targetPackage = targetPackage
        )

        statusText.text = buildStatusText()

        Toast.makeText(this, "Konfigurasi tersimpan", Toast.LENGTH_SHORT).show()
    }

    private fun buildStatusText(): String {
        return """
            Konfigurasi aktif:

            Webhook:
            ${AppConfig.getWebhookUrl(this)}

            Target Package:
            ${AppConfig.getTargetPackage(this)}
        """.trimIndent()
    }
}
EOS
```

### 9.3 NotificationPayload.kt

```bash
cat > app/src/main/java/com/example/notiflistener/NotificationPayload.kt <<'EOS'
package com.example.notiflistener

data class NotificationPayload(
    val packageName: String,
    val appName: String?,
    val title: String?,
    val text: String?,
    val subText: String?,
    val bigText: String?,
    val textLines: List<String>,
    val notificationKey: String?,
    val notificationId: Int,
    val notificationTag: String?,
    val groupKey: String?,
    val postTime: Long,
    val notificationWhen: Long
)
EOS
```

### 9.4 WebhookClient.kt

```bash
cat > app/src/main/java/com/example/notiflistener/WebhookClient.kt <<'EOS'
package com.example.notiflistener

import android.util.Log
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.TimeUnit

object WebhookClient {

    private const val tag = "NotifListenerDebug"

    private val client = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .writeTimeout(10, TimeUnit.SECONDS)
        .readTimeout(10, TimeUnit.SECONDS)
        .build()

    fun send(
        webhookUrl: String,
        payload: NotificationPayload
    ) {
        try {
            val json = JSONObject().apply {
                put("package_name", payload.packageName)
                put("app_name", payload.appName)
                put("title", payload.title)
                put("text", payload.text)
                put("sub_text", payload.subText)
                put("big_text", payload.bigText)
                put("text_lines", JSONArray(payload.textLines))
                put("notification_key", payload.notificationKey)
                put("notification_id", payload.notificationId)
                put("notification_tag", payload.notificationTag)
                put("group_key", payload.groupKey)
                put("post_time", payload.postTime)
                put("notification_when", payload.notificationWhen)
            }

            Log.d(tag, "Payload: $json")

            val body = json.toString()
                .toRequestBody("application/json; charset=utf-8".toMediaType())

            val request = Request.Builder()
                .url(webhookUrl)
                .post(body)
                .addHeader("Content-Type", "application/json")
                .build()

            client.newCall(request).execute().use { response ->
                Log.d(tag, "Webhook response code: ${response.code}")
                Log.d(tag, "Webhook response body: ${response.body?.string()}")
            }

        } catch (e: Exception) {
            Log.e(tag, "Webhook error: ${e.message}", e)
        }
    }
}
EOS
```

### 9.5 MyNotificationListener.kt

```bash
cat > app/src/main/java/com/example/notiflistener/MyNotificationListener.kt <<'EOS'
package com.example.notiflistener

import android.app.Notification
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import android.util.Log
import kotlin.concurrent.thread

class MyNotificationListener : NotificationListenerService() {

    private val tag = "NotifListenerDebug"

    override fun onListenerConnected() {
        super.onListenerConnected()
        Log.d(tag, "Notification Listener CONNECTED")
    }

    override fun onListenerDisconnected() {
        super.onListenerDisconnected()
        Log.d(tag, "Notification Listener DISCONNECTED")
    }

    override fun onNotificationPosted(sbn: StatusBarNotification) {
        super.onNotificationPosted(sbn)

        val targetPackage = AppConfig.getTargetPackage(this)
        val webhookUrl = AppConfig.getWebhookUrl(this)

        Log.d(tag, "Notification posted from package: ${sbn.packageName}")
        Log.d(tag, "Current target package: $targetPackage")

        if (sbn.packageName != targetPackage) {
            Log.d(tag, "Ignored package: ${sbn.packageName}")
            return
        }

        val extras = sbn.notification.extras

        val title = extras.getString(Notification.EXTRA_TITLE)
        val text = extras.getCharSequence(Notification.EXTRA_TEXT)?.toString()
        val subText = extras.getCharSequence(Notification.EXTRA_SUB_TEXT)?.toString()
        val bigText = extras.getCharSequence(Notification.EXTRA_BIG_TEXT)?.toString()

        val rawLines = extras.getCharSequenceArray(Notification.EXTRA_TEXT_LINES)
        val textLines = rawLines?.map { it.toString() } ?: emptyList()

        Log.d(tag, "Matched target notification")
        Log.d(tag, "Title: $title")
        Log.d(tag, "Text: $text")
        Log.d(tag, "BigText: $bigText")
        Log.d(tag, "TextLines: $textLines")
        Log.d(tag, "NotificationKey: ${sbn.key}")
        Log.d(tag, "NotificationId: ${sbn.id}")
        Log.d(tag, "NotificationTag: ${sbn.tag}")
        Log.d(tag, "GroupKey: ${sbn.groupKey}")
        Log.d(tag, "PostTime: ${sbn.postTime}")
        Log.d(tag, "When: ${sbn.notification.`when`}")
        Log.d(tag, "Sending webhook to: $webhookUrl")

        val appName = try {
            val appInfo = packageManager.getApplicationInfo(sbn.packageName, 0)
            packageManager.getApplicationLabel(appInfo).toString()
        } catch (e: Exception) {
            null
        }

        val payload = NotificationPayload(
            packageName = sbn.packageName,
            appName = appName,
            title = title,
            text = text,
            subText = subText,
            bigText = bigText,
            textLines = textLines,
            notificationKey = sbn.key,
            notificationId = sbn.id,
            notificationTag = sbn.tag,
            groupKey = sbn.groupKey,
            postTime = sbn.postTime,
            notificationWhen = sbn.notification.`when`
        )

        thread {
            WebhookClient.send(
                webhookUrl = webhookUrl,
                payload = payload
            )
        }
    }
}
EOS
```

---

## 10. Build APK

Buat Gradle wrapper:

```bash
cd ~/NotificationListenerApp
gradle wrapper
chmod +x gradlew
```

Build:

```bash
./gradlew clean assembleDebug
```

Copy APK:

```bash
cp app/build/outputs/apk/debug/app-debug.apk ~/notification-listener.apk
ls -lh ~/notification-listener.apk
```

Install ke HP:

```bash
adb install -r ~/notification-listener.apk
```

---

## 11. Aktivasi Notification Access di Android

Setelah aplikasi terinstall:

1. Buka aplikasi **Notification Listener**.
2. Isi Webhook URL dan Target Package.
3. Tekan **Simpan Konfigurasi**.
4. Tekan **Buka Notification Access**.
5. Aktifkan akses untuk aplikasi **Notification Listener**.

Jika muncul **Restricted Settings** di Android 13+:

1. Buka **Settings > Apps > Notification Listener**.
2. Tekan titik tiga di kanan atas.
3. Pilih **Allow restricted settings**.
4. Masukkan PIN/pola/fingerprint.
5. Kembali ke **Notification Access**.
6. Aktifkan permission.

---

## 12. Webhook Server Node.js

### 12.1 Install Node.js

```bash
apt update
apt install -y nodejs npm
```

Buat folder:

```bash
mkdir -p /opt/notif-webhook
cd /opt/notif-webhook
npm init -y
npm install express
```

### 12.2 Full server.js

Simpan ke:

```text
/opt/notif-webhook/server.js
```

```js
const express = require("express");
const fs = require("fs");
const path = require("path");

const app = express();
const PORT = 8080;

app.use(express.json({ limit: "2mb" }));

const logDir = "/opt/notif-webhook/logs";
const rawLogFile = path.join(logDir, "notifications.log");
const trxLogFile = path.join(logDir, "transactions.log");
const errorLogFile = path.join(logDir, "errors.log");

if (!fs.existsSync(logDir)) {
  fs.mkdirSync(logDir, { recursive: true });
}

function writeJsonLine(filePath, data) {
  fs.appendFileSync(filePath, JSON.stringify(data) + "\n");
}

function parseRupiahToNumber(value) {
  if (!value) return null;

  let clean = String(value)
    .replace(/rp/gi, "")
    .replace(/\s/g, "")
    .trim();

  clean = clean.replace(/,\d{1,2}$/, "");
  clean = clean.replace(/\./g, "");

  const number = Number(clean);

  return Number.isFinite(number) ? number : null;
}

function normalizeAmountText(value) {
  if (!value) return null;
  return String(value).replace(/\s+/g, "");
}

function findAllRupiah(sourceText) {
  if (!sourceText) return [];

  const matches = String(sourceText).match(/Rp\s?[\d.]+(?:,\d{1,2})?/gi) || [];

  return matches.map((item) => ({
    amount_text: normalizeAmountText(item),
    amount_number: parseRupiahToNumber(item),
  }));
}

function findAllTransactionsFromText(sourceText) {
  if (!sourceText) return [];

  const text = String(sourceText);
  const results = [];

  const regex =
    /(Rp\s?[\d.]+(?:,\d{1,2})?)\s+berhasil diterima\.?\s*ID transaksi:\s*([A-Za-z0-9_-]+)/gi;

  let match;
  while ((match = regex.exec(text)) !== null) {
    results.push({
      amount_text: normalizeAmountText(match[1]),
      amount_number: parseRupiahToNumber(match[1]),
      transaction_id: match[2],
      source_text: match[0],
      parser: "amount_received_with_transaction_id",
    });
  }

  return results;
}

function findTransactionId(sourceText) {
  if (!sourceText) return null;

  const text = String(sourceText);
  const match = text.match(/ID transaksi:\s*([A-Za-z0-9_-]+)/i);

  return match ? match[1] : null;
}

function parseSingleNotificationText(sourceText) {
  if (!sourceText) return null;

  const text = String(sourceText);
  const transactionMatches = findAllTransactionsFromText(text);

  if (transactionMatches.length > 0) {
    return transactionMatches[transactionMatches.length - 1];
  }

  const receivedAmountMatch = text.match(
    /(Rp\s?[\d.]+(?:,\d{1,2})?)\s+berhasil diterima/i
  );

  const transactionId = findTransactionId(text);

  if (receivedAmountMatch || transactionId) {
    return {
      amount_text: receivedAmountMatch
        ? normalizeAmountText(receivedAmountMatch[1])
        : null,
      amount_number: receivedAmountMatch
        ? parseRupiahToNumber(receivedAmountMatch[1])
        : null,
      transaction_id: transactionId,
      source_text: text,
      parser: "fallback_received_or_transaction_id",
    };
  }

  return null;
}

function parseTransaction(body) {
  const title = body.title || "";
  const text = body.text || "";
  const subText = body.sub_text || "";
  const bigText = body.big_text || "";
  const textLines = Array.isArray(body.text_lines) ? body.text_lines : [];

  const candidates = [];

  for (const line of textLines) {
    if (line) candidates.push(String(line));
  }

  if (bigText) candidates.push(String(bigText));
  if (text) candidates.push(String(text));
  if (subText) candidates.push(String(subText));

  const fullText = [title, text, subText, bigText, ...textLines]
    .filter(Boolean)
    .map(String)
    .join(" ")
    .trim();

  if (fullText) candidates.push(fullText);

  let allTransactions = [];

  for (const candidate of candidates) {
    const found = findAllTransactionsFromText(candidate);
    allTransactions = allTransactions.concat(found);
  }

  const uniqueMap = new Map();

  for (const trx of allTransactions) {
    if (trx.transaction_id) {
      uniqueMap.set(trx.transaction_id, trx);
    }
  }

  const uniqueTransactions = Array.from(uniqueMap.values());

  let selected = uniqueTransactions.length > 0
    ? uniqueTransactions[uniqueTransactions.length - 1]
    : null;

  if (!selected) {
    for (const candidate of candidates) {
      const parsed = parseSingleNotificationText(candidate);

      if (parsed) {
        selected = parsed;
      }
    }
  }

  const allAmounts = findAllRupiah(fullText);
  const lowerText = fullText.toLowerCase();

  const isQrisPayment =
    lowerText.includes("qris") ||
    lowerText.includes("berhasil diterima") ||
    lowerText.includes("pembayaran diterima") ||
    lowerText.includes("pembayaran qris");

  return {
    is_qris_payment: isQrisPayment,
    amount_text: selected ? selected.amount_text : null,
    amount_number: selected ? selected.amount_number : null,
    transaction_id: selected ? selected.transaction_id : null,
    selected_transaction: selected,
    all_transactions: uniqueTransactions,
    all_amounts: allAmounts,
    source_text: fullText,
  };
}

function handleNotification(req, res) {
  try {
    const receivedAt = new Date().toISOString();
    const trx = parseTransaction(req.body);

    const payload = {
      received_at: receivedAt,
      ip: req.ip,
      package_name: req.body.package_name || null,
      app_name: req.body.app_name || null,
      title: req.body.title || null,
      text: req.body.text || null,
      sub_text: req.body.sub_text || null,
      big_text: req.body.big_text || null,
      text_lines: Array.isArray(req.body.text_lines) ? req.body.text_lines : [],
      notification_key: req.body.notification_key || null,
      notification_id:
        typeof req.body.notification_id !== "undefined"
          ? req.body.notification_id
          : null,
      notification_tag: req.body.notification_tag || null,
      group_key: req.body.group_key || null,
      post_time: req.body.post_time || null,
      notification_when: req.body.notification_when || null,
      parsed: trx,
      raw: req.body,
    };

    console.log("Notifikasi masuk:");
    console.log(JSON.stringify(payload, null, 2));

    writeJsonLine(rawLogFile, payload);

    if (
      trx.is_qris_payment &&
      trx.amount_number !== null &&
      trx.transaction_id
    ) {
      writeJsonLine(trxLogFile, payload);
    }

    res.json({
      success: true,
      message: "Notification received",
      received_at: receivedAt,
      parsed: trx,
    });
  } catch (error) {
    const errorPayload = {
      received_at: new Date().toISOString(),
      message: error.message,
      stack: error.stack,
      body: req.body,
    };

    console.error("Webhook error:");
    console.error(errorPayload);

    writeJsonLine(errorLogFile, errorPayload);

    res.status(500).json({
      success: false,
      message: "Internal server error",
      error: error.message,
    });
  }
}

app.post("/wehbook/notifikasi", handleNotification);
app.post("/webhook/notifikasi", handleNotification);

app.get("/", (req, res) => {
  res.json({
    service: "Notification Webhook",
    status: "running",
    endpoints: [
      "POST /wehbook/notifikasi",
      "POST /webhook/notifikasi",
    ],
    log_files: {
      notifications: rawLogFile,
      transactions: trxLogFile,
      errors: errorLogFile,
    },
  });
});

app.listen(PORT, "0.0.0.0", () => {
  console.log(`Webhook running on http://0.0.0.0:${PORT}`);
});
```

---

## 13. Jalankan Webhook

Jalankan manual:

```bash
cd /opt/notif-webhook
node server.js
```

Test:

```bash
curl http://127.0.0.1:8080/
```

Test POST:

```bash
curl -X POST http://127.0.0.1:8080/wehbook/notifikasi \
  -H "Content-Type: application/json" \
  -d '{
    "package_name": "com.gojek.resto",
    "app_name": "GoFood Merchant",
    "title": "Pembayaran QRIS diterima!",
    "text": "Rp250 berhasil diterima. ID transaksi: TEST250",
    "text_lines": []
  }'
```

---

## 14. Jadikan Webhook sebagai Service

Buat service:

```bash
cat > /etc/systemd/system/notif-webhook.service <<'EOS'
[Unit]
Description=Notification Webhook Receiver
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/notif-webhook
ExecStart=/usr/bin/node /opt/notif-webhook/server.js
Restart=always
RestartSec=3
User=root
Environment=NODE_ENV=production

[Install]
WantedBy=multi-user.target
EOS
```

Aktifkan:

```bash
systemctl daemon-reload
systemctl enable notif-webhook
systemctl restart notif-webhook
systemctl status notif-webhook --no-pager
```

Log service:

```bash
journalctl -u notif-webhook -f
```

---

## 15. Membuka Firewall

Jika menggunakan UFW:

```bash
ufw allow 8080/tcp
ufw status
```

Cek port:

```bash
ss -tulpn | grep 8080
```

Output harus listen di:

```text
0.0.0.0:8080
```

Bukan:

```text
127.0.0.1:8080
```

---

## 16. Format Payload dari Android

Contoh data yang dikirim Android:

```json
{
  "package_name": "com.gojek.resto",
  "app_name": "GoFood Merchant",
  "title": "Pembayaran QRIS diterima!",
  "text": "Rp1.000 berhasil diterima. ID transaksi: vAgqQtID",
  "sub_text": null,
  "big_text": null,
  "text_lines": [],
  "notification_key": "0|com.gojek.resto|1|Transaction|10501",
  "notification_id": 1,
  "notification_tag": "Transaction",
  "group_key": "0|com.gojek.resto|g:Transaction|10501",
  "post_time": 1780117221063,
  "notification_when": 1780117221063
}
```

---

## 17. Format Hasil Parsing

Contoh response server:

```json
{
  "success": true,
  "message": "Notification received",
  "received_at": "2026-05-30T05:00:23.278Z",
  "parsed": {
    "is_qris_payment": true,
    "amount_text": "Rp1.000",
    "amount_number": 1000,
    "transaction_id": "vAgqQtID",
    "selected_transaction": {
      "amount_text": "Rp1.000",
      "amount_number": 1000,
      "transaction_id": "vAgqQtID"
    },
    "all_transactions": [],
    "all_amounts": [
      {
        "amount_text": "Rp1.000",
        "amount_number": 1000
      }
    ],
    "source_text": "Pembayaran QRIS diterima! Rp1.000 berhasil diterima. ID transaksi: vAgqQtID"
  }
}
```

---

## 18. Menampilkan Log dengan Rapi

Install jq:

```bash
apt install -y jq
```

Raw log:

```bash
tail -n 20 /opt/notif-webhook/logs/notifications.log | jq
```

Transaksi:

```bash
tail -n 20 /opt/notif-webhook/logs/transactions.log | jq
```

Realtime:

```bash
tail -f /opt/notif-webhook/logs/transactions.log | jq
```

Tampilkan ringkas:

```bash
tail -n 20 /opt/notif-webhook/logs/transactions.log | jq -r '"\(.received_at) | \(.app_name) | \(.parsed.amount_text) | ID: \(.parsed.transaction_id) | \(.text)"'
```

Buat shortcut:

```bash
cat > /usr/local/bin/log-transaksi <<'EOS'
#!/bin/bash
tail -n 30 /opt/notif-webhook/logs/transactions.log | jq '{
  waktu: .received_at,
  app: .app_name,
  package: .package_name,
  title: .title,
  text: .text,
  nominal: .parsed.amount_text,
  nominal_number: .parsed.amount_number,
  transaction_id: .parsed.transaction_id,
  notification_key: .notification_key
}'
EOS

chmod +x /usr/local/bin/log-transaksi
```

Jalankan:

```bash
log-transaksi
```

---

## 19. Jika Transaksi Sudah Banyak

File log bagus untuk debugging, tapi transaksi banyak sebaiknya masuk ke database.

### 19.1 Opsi Log Rotation

Install:

```bash
apt install -y logrotate
```

Buat config:

```bash
cat > /etc/logrotate.d/notif-webhook <<'EOS'
/opt/notif-webhook/logs/*.log {
    daily
    rotate 14
    compress
    missingok
    notifempty
    copytruncate
}
EOS
```

Test:

```bash
logrotate -d /etc/logrotate.d/notif-webhook
```

### 19.2 Opsi SQLite

Install package:

```bash
cd /opt/notif-webhook
npm install better-sqlite3
```

Buat `db.js`:

```bash
cat > /opt/notif-webhook/db.js <<'EOS'
const Database = require("better-sqlite3");

const db = new Database("/opt/notif-webhook/transactions.db");

db.exec(`
CREATE TABLE IF NOT EXISTS transactions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    transaction_id TEXT UNIQUE,
    amount_number INTEGER,
    amount_text TEXT,
    app_name TEXT,
    package_name TEXT,
    title TEXT,
    text TEXT,
    notification_key TEXT,
    post_time INTEGER,
    notification_when INTEGER,
    received_at TEXT,
    raw_json TEXT
);

CREATE INDEX IF NOT EXISTS idx_transactions_received_at
ON transactions(received_at);

CREATE INDEX IF NOT EXISTS idx_transactions_amount
ON transactions(amount_number);
`);

function saveTransaction(payload) {
    const trx = payload.parsed || {};

    if (!trx.transaction_id || trx.amount_number === null) {
        return {
            inserted: false,
            reason: "invalid_transaction"
        };
    }

    const stmt = db.prepare(`
        INSERT OR IGNORE INTO transactions (
            transaction_id,
            amount_number,
            amount_text,
            app_name,
            package_name,
            title,
            text,
            notification_key,
            post_time,
            notification_when,
            received_at,
            raw_json
        ) VALUES (
            @transaction_id,
            @amount_number,
            @amount_text,
            @app_name,
            @package_name,
            @title,
            @text,
            @notification_key,
            @post_time,
            @notification_when,
            @received_at,
            @raw_json
        )
    `);

    const result = stmt.run({
        transaction_id: trx.transaction_id,
        amount_number: trx.amount_number,
        amount_text: trx.amount_text,
        app_name: payload.app_name,
        package_name: payload.package_name,
        title: payload.title,
        text: payload.text,
        notification_key: payload.notification_key,
        post_time: payload.post_time,
        notification_when: payload.notification_when,
        received_at: payload.received_at,
        raw_json: JSON.stringify(payload)
    });

    return {
        inserted: result.changes > 0,
        duplicate: result.changes === 0
    };
}

function getLatestTransactions(limit = 50) {
    return db.prepare(`
        SELECT
            transaction_id,
            amount_number,
            amount_text,
            app_name,
            package_name,
            title,
            text,
            received_at
        FROM transactions
        ORDER BY id DESC
        LIMIT ?
    `).all(limit);
}

function getSummaryToday() {
    return db.prepare(`
        SELECT
            COUNT(*) AS total_transactions,
            COALESCE(SUM(amount_number), 0) AS total_amount
        FROM transactions
        WHERE date(received_at) = date('now')
    `).get();
}

module.exports = {
    saveTransaction,
    getLatestTransactions,
    getSummaryToday
};
EOS
```

Tambahkan ke `server.js` jika ingin mengaktifkan database:

```js
const {
  saveTransaction,
  getLatestTransactions,
  getSummaryToday
} = require("./db");
```

Tambahkan endpoint:

```js
app.get("/transactions", (req, res) => {
  const limit = Number(req.query.limit || 50);
  const safeLimit = Math.min(Math.max(limit, 1), 500);

  res.json({
    success: true,
    data: getLatestTransactions(safeLimit)
  });
});

app.get("/summary/today", (req, res) => {
  res.json({
    success: true,
    data: getSummaryToday()
  });
});
```

---

## 20. Cek Log Android via ADB

Cek device:

```bash
adb devices
```

Jika unauthorized, lihat HP dan izinkan USB debugging.

Bersihkan log:

```bash
adb logcat -c
```

Pantau listener:

```bash
adb logcat | grep NotifListenerDebug
```

Cek permission notification listener:

```bash
adb shell settings get secure enabled_notification_listeners
```

Cek package aplikasi merchant:

```bash
adb shell pm list packages | grep -i gojek
adb shell pm list packages | grep -i resto
adb shell pm list packages | grep -i gopay
```

---

## 21. Troubleshooting

### 21.1 APK tidak bisa dibuka

Penyebab umum:

- `AppCompatActivity` dipakai, tapi theme bukan AppCompat.
- Dependency AppCompat dihapus tapi import masih ada.
- Crash runtime.

Solusi:

- Gunakan `android.app.Activity`.
- Cek log:

```bash
adb logcat -d | grep -iE "fatal|exception|AndroidRuntime|notiflistener"
```

### 21.2 Notification Access restricted

Pada Android 13+:

```text
Settings > Apps > Notification Listener > titik tiga > Allow restricted settings
```

Lalu aktifkan ulang Notification Access.

### 21.3 Listener tidak mengirim data

Cek log:

```bash
adb logcat | grep NotifListenerDebug
```

Jika muncul:

```text
Ignored package: com.gojek.resto
```

Berarti target package tidak cocok.

Pastikan di aplikasi:

```text
Target Package:
com.gojek.resto
```

### 21.4 Webhook tidak menerima data

Cek:

```bash
curl http://127.0.0.1:8080/
ss -tulpn | grep 8080
ufw status
journalctl -u notif-webhook -f
```

Pastikan Android bisa buka:

```text
http://192.168.18.102:8080/
```

### 21.5 Nominal salah

Pastikan field `text`, `big_text`, dan `text_lines` dikirim.

Cek raw log:

```bash
tail -n 5 /opt/notif-webhook/logs/notifications.log | jq
```

### 21.6 ID transaksi sama terus

Jangan gunakan:

```text
notification_key
```

sebagai ID transaksi. Android notification key bisa sama karena aplikasi merchant mengupdate notifikasi lama.

Gunakan:

```text
ID transaksi: XXXXX
```

dari field `text`, `big_text`, atau `text_lines`.

---

## 22. Perintah Operasional Harian

Status webhook:

```bash
systemctl status notif-webhook --no-pager
```

Restart webhook:

```bash
systemctl restart notif-webhook
```

Log realtime service:

```bash
journalctl -u notif-webhook -f
```

Log transaksi:

```bash
tail -f /opt/notif-webhook/logs/transactions.log | jq
```

Cek port:

```bash
ss -tulpn | grep 8080
```

Test webhook:

```bash
curl -X POST http://127.0.0.1:8080/wehbook/notifikasi \
  -H "Content-Type: application/json" \
  -d '{
    "package_name": "com.gojek.resto",
    "app_name": "GoFood Merchant",
    "title": "Pembayaran QRIS diterima!",
    "text": "Rp1.000 berhasil diterima. ID transaksi: TEST1000",
    "text_lines": []
  }'
```

---

## 23. Catatan Keamanan dan Legal

Notification Listener membaca data sensitif dari notifikasi Android. Gunakan hanya pada perangkat dan akun milik sendiri atau dengan izin yang sah.

Data yang mungkin terbaca:

- Nominal transaksi
- ID transaksi
- Pesan pribadi
- OTP
- Detail aplikasi lain

Rekomendasi keamanan:

1. Filter hanya package yang dibutuhkan.
2. Jangan kirim semua notifikasi ke server.
3. Gunakan jaringan internal/VPN.
4. Gunakan HTTPS jika server diakses dari luar LAN.
5. Batasi akses port webhook dengan firewall.
6. Jangan simpan data sensitif yang tidak diperlukan.

---

## 24. Ringkasan Konfigurasi Final

Android app:

```text
Webhook URL:
http://192.168.18.102:8080/wehbook/notifikasi

Target Package:
com.gojek.resto
```

Webhook server:

```text
Path:
POST /wehbook/notifikasi
POST /webhook/notifikasi

Port:
8080

Log:
- /opt/notif-webhook/logs/notifications.log
- /opt/notif-webhook/logs/transactions.log
- /opt/notif-webhook/logs/errors.log
```

Build APK:

```bash
cd ~/NotificationListenerApp
./gradlew clean assembleDebug
cp app/build/outputs/apk/debug/app-debug.apk ~/notification-listener.apk
```

Install APK:

```bash
adb install -r ~/notification-listener.apk
```
