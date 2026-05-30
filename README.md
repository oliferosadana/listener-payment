# Aplikasi Pembayaran QRIS Dinamis

Aplikasi pembayaran sederhana menggunakan Go. QRIS dinamis dibuat dari QRIS statis memakai package `github.com/DioSaputra28/qris-statis-to-dinamis/parser`, lalu dirender sebagai gambar QR PNG.

## Menjalankan

```powershell
go mod tidy
go run .
```

Buka `http://localhost:8080`.

## Konfigurasi

Opsional:

```powershell
$env:STORE_NAME="Nama Toko"
$env:STATIC_QRIS="000201010211..."
$env:PORT="8080"
$env:LISTENER_API_KEY="ganti-dengan-token-rahasia"
$env:PUBLIC_BASE_URL="http://IP-KOMPUTER-PEMBAYARAN:8080"
$env:FCM_WORKER_URL="http://192.168.18.102:3000"
$env:FCM_WORKER_API_KEY="api-key-fcm-worker"
go run .
```

Jika `STATIC_QRIS` tidak diisi, tempel string QRIS statis langsung di form.

## Catatan

- Data transaksi disimpan in-memory, jadi akan hilang saat server berhenti.
- Status pembayaran belum otomatis terhubung ke payment gateway atau webhook. Tombol `Tandai Lunas` hanya untuk demo.
- Untuk produksi, gunakan QRIS statis merchant resmi dan tambahkan penyimpanan database serta validasi status pembayaran dari penyedia QRIS/payment gateway.

## Konfigurasi FCM Worker

Repo `github.com/agusibrahim/fcm_worker` berjalan sebagai server terpisah. Server itu menerima pesan FCM, lalu meneruskan payload mentah ke webhook aplikasi pembayaran ini.

Jalankan aplikasi pembayaran ini dulu, lalu atur credential di `fcm_worker` dengan:

- `webhook_url`: `http://IP-KOMPUTER:8080/api/notifications`
- `webhook_headers`: `{"X-API-Key":"nilai_LISTENER_API_KEY"}`

Contoh request ke API `fcm_worker`:

```bash
curl -X POST http://localhost:3000/api/credentials \
  -H "X-API-Key: API_KEY_FCM_WORKER" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "QRIS Notification",
    "api_key": "FIREBASE_API_KEY",
    "app_id": "FIREBASE_APP_ID",
    "project_id": "FIREBASE_PROJECT_ID",
    "webhook_url": "http://IP-KOMPUTER:8080/api/notifications",
    "webhook_headers": {
      "X-API-Key": "nilai_LISTENER_API_KEY"
    },
    "topics": []
  }'
```

Endpoint aplikasi pembayaran akan mencari nominal seperti `Rp1.000` dari seluruh JSON payload FCM, termasuk field nested seperti `notification.body` atau `data.message`, lalu mencocokkan dengan transaksi yang masih `menunggu`.

### Registrasi dari halaman aplikasi

Aplikasi pembayaran juga menyediakan form **Integrasi FCM Worker** di halaman utama. Isi `.env` berikut sebelum menjalankan aplikasi:

```env
PUBLIC_BASE_URL=http://IP-KOMPUTER-PEMBAYARAN:8080
FCM_WORKER_URL=http://192.168.18.102:3000
FCM_WORKER_API_KEY=api-key-fcm-worker
LISTENER_API_KEY=token-webhook-pembayaran
```

Form tersebut akan memanggil API dokumentasi `fcm_worker`:

```text
POST /api/credentials
X-API-Key: FCM_WORKER_API_KEY
```

Payload yang dikirim mengikuti `CreateCredentialRequest`: `name`, `api_key`, `app_id`, `project_id`, `webhook_url`, `webhook_headers`, dan `topics`. Field `webhook_url` otomatis diarahkan ke `PUBLIC_BASE_URL + /api/notifications`, sedangkan `webhook_headers` otomatis berisi `X-API-Key: LISTENER_API_KEY`.
