# Dokumentasi Sistem Pembayaran QRIS Otomatis

Dokumentasi ini menjelaskan cara kerja, konfigurasi, deployment, dan cara mengintegrasikan sistem pembayaran QRIS otomatis ke project lain.

Sistem ini terdiri dari tiga bagian utama:

1. **Aplikasi Payment QRIS**: membuat QRIS dinamis, menampilkan halaman pembayaran, dan menyimpan status transaksi.
2. **Android Notification Listener**: membaca notifikasi aplikasi merchant, misalnya GoFood Merchant, lalu mengirim payload ke webhook.
3. **Notification Webhook Server**: menerima payload Android, memilih transaksi QRIS terbaru dari notifikasi, lalu meneruskan ke aplikasi payment untuk auto-verifikasi.

---

## 1. Arsitektur

```text
Pembeli scan QRIS
        |
        v
Merchant app menerima notifikasi QRIS
        |
        v
Android Notification Listener
        |
        | POST http://SERVER/webhook/notifikasi
        v
Node Notification Webhook
        |
        | parsing nominal + ID transaksi terbaru
        | forward ke payment app
        v
Go Payment App
        |
        | cocokkan nominal dengan transaksi menunggu
        v
Status berubah: menunggu -> lunas
```

Contoh deployment saat ini:

```text
Server: 192.168.18.102

Node webhook:
http://192.168.18.102
http://192.168.18.102/webhook/notifikasi
http://192.168.18.102/wehbook/notifikasi

Payment app:
http://192.168.18.102:8080
```

---

## 2. Komponen Aplikasi Payment

File utama:

```text
main.go
```

Fungsi utama:

- Membuat QRIS dinamis dari QRIS statis merchant.
- Menampilkan halaman pembayaran.
- Menyediakan status transaksi via polling.
- Menerima webhook pembayaran.
- Mencocokkan nominal notifikasi dengan transaksi yang masih `menunggu`.
- Mengubah status transaksi menjadi `lunas` jika cocok.

Endpoint penting:

```text
GET  /
POST /payments
GET  /payments/{id}
GET  /payments/{id}/qr.png
GET  /payments/{id}/status
POST /payments/{id}/paid
POST /api/notifications
POST /webhook/notifikasi
POST /wehbook/notifikasi
```

Catatan:

- `/api/notifications` membutuhkan API key.
- `/webhook/notifikasi` dan `/wehbook/notifikasi` disediakan agar kompatibel dengan Android listener dan Node forwarder.

---

## 3. Konfigurasi Payment App

Gunakan file `.env`:

```env
STORE_NAME=Toko Demo QRIS
STATIC_QRIS=000201010211...
PORT=8080
LISTENER_API_KEY=bayarmasuk-w38s-2026
PUBLIC_BASE_URL=http://192.168.18.102:8080
FCM_WORKER_URL=http://192.168.18.102:3000
FCM_WORKER_API_KEY=
```

Field penting:

```text
STORE_NAME
Nama toko yang tampil di halaman payment.

STATIC_QRIS
String QRIS statis merchant. Wajib untuk generate QRIS dinamis.

PORT
Port aplikasi payment. Default: 8080.

LISTENER_API_KEY
Token untuk endpoint /api/notifications.

PUBLIC_BASE_URL
URL publik payment app jika digunakan oleh integrasi lain.
```

---

## 4. Menjalankan Payment App Secara Lokal

```powershell
cd D:\ProjectApp\payment
go mod tidy
go run .
```

Buka:

```text
http://localhost:8080
```

Build Windows:

```powershell
go build -o payment.exe .
```

Build Linux dari Windows:

```powershell
$env:GOOS="linux"
$env:GOARCH="amd64"
$env:CGO_ENABLED="0"
go build -o payment-linux-amd64 .
Remove-Item Env:\GOOS
Remove-Item Env:\GOARCH
Remove-Item Env:\CGO_ENABLED
```

---

## 5. Deployment Payment App di Linux

Contoh lokasi deployment:

```text
/opt/payment/payment
/opt/payment/.env
```

Upload binary dan env:

```bash
mkdir -p /opt/payment
chmod 755 /opt/payment/payment
```

Systemd service:

```ini
[Unit]
Description=QRIS Payment App
After=network.target

[Service]
Type=simple
WorkingDirectory=/opt/payment
ExecStart=/opt/payment/payment
Restart=always
RestartSec=3
Environment=PORT=8080

[Install]
WantedBy=multi-user.target
```

Simpan sebagai:

```text
/etc/systemd/system/payment-app.service
```

Aktifkan:

```bash
systemctl daemon-reload
systemctl enable payment-app
systemctl restart payment-app
systemctl status payment-app --no-pager
```

---

## 6. Node Notification Webhook

Node webhook berguna sebagai penerima utama dari Android listener. Server ini:

- menerima payload Android,
- menyimpan log notifikasi,
- parsing semua transaksi di `text_lines`,
- memilih transaksi terbaru,
- forward transaksi terbaru ke payment app.

Lokasi contoh:

```text
/opt/notif-webhook/server.js
/opt/notif-webhook/logs/notifications.log
/opt/notif-webhook/logs/transactions.log
/opt/notif-webhook/logs/errors.log
```

Environment penting:

```text
PORT=80
PAYMENT_WEBHOOK_URL=http://127.0.0.1:8080/webhook/notifikasi
```

Route yang diterima:

```text
POST /
POST /webhook/notifikasi
POST /wehbook/notifikasi
```

`POST /` disediakan karena beberapa Android listener hanya mengirim ke host root, misalnya:

```text
http://192.168.18.102
```

Namun konfigurasi yang lebih rapi tetap:

```text
http://192.168.18.102/webhook/notifikasi
```

---

## 7. Systemd Service Node Webhook

```ini
[Unit]
Description=Notification Listener Webhook
After=network.target payment-app.service
Wants=payment-app.service

[Service]
Type=simple
WorkingDirectory=/opt/notif-webhook
ExecStart=/usr/bin/node /opt/notif-webhook/server.js
Restart=always
RestartSec=3
Environment=PORT=80
Environment=PAYMENT_WEBHOOK_URL=http://127.0.0.1:8080/webhook/notifikasi

[Install]
WantedBy=multi-user.target
```

Simpan sebagai:

```text
/etc/systemd/system/notif-webhook.service
```

Aktifkan:

```bash
systemctl daemon-reload
systemctl enable notif-webhook
systemctl restart notif-webhook
systemctl status notif-webhook --no-pager
```

---

## 8. Konfigurasi Android Notification Listener

Target package GoFood Merchant:

```text
com.gojek.resto
```

Webhook URL yang disarankan:

```text
http://192.168.18.102/webhook/notifikasi
```

Jika aplikasi listener hanya mendukung host tanpa path, gunakan:

```text
http://192.168.18.102
```

Server tetap menerima `POST /`.

Payload Android yang didukung:

```json
{
  "package_name": "com.gojek.resto",
  "app_name": "GoFood Merchant",
  "title": "Pembayaran QRIS diterima!",
  "text": "Rp1 berhasil diterima. ID transaksi: tKT82AID",
  "text_lines": [
    "Rp1 berhasil diterima. ID transaksi: tKT82AID",
    "Rp500 berhasil diterima. ID transaksi: apFEOpID"
  ],
  "notification_key": "0|com.gojek.resto|1|Transaction|10512",
  "notification_id": 1,
  "notification_tag": "Transaction",
  "group_key": "0|com.gojek.resto|1|Transaction|10512",
  "post_time": 1780142825696,
  "notification_when": 1780142825664
}
```

Penting:

- Field `text` sering berisi transaksi lama.
- Field `text_lines` biasanya berisi daftar transaksi, dan transaksi terbaru berada di baris terakhir.
- Node webhook memilih transaksi terbaru dari hasil parsing `text_lines`.

---

## 9. Cara Kerja Auto-Verifikasi

Payment app hanya menandai transaksi `lunas` jika kondisi berikut terpenuhi:

```text
Status transaksi = menunggu
Nominal transaksi = nominal notifikasi
Transaksi dibuat kurang dari 1 jam
```

Contoh:

```text
Transaksi payment app:
Rp 500, status menunggu

Notifikasi masuk:
Rp500 berhasil diterima. ID transaksi: apFEOpID

Hasil:
Status berubah menjadi lunas
```

Jika tidak ada transaksi nominal yang cocok, payment app membalas:

```json
{
  "matched": false,
  "amount": 500,
  "message": "notifikasi diterima, tapi tidak ada transaksi menunggu dengan nominal ini"
}
```

---

## 10. Testing Webhook

Test Node webhook:

```bash
curl -X POST http://127.0.0.1/webhook/notifikasi \
  -H 'Content-Type: application/json' \
  --data-raw '{
    "package_name":"com.gojek.resto",
    "app_name":"GoFood Merchant",
    "title":"Pembayaran QRIS diterima!",
    "text":"Rp1 berhasil diterima. ID transaksi: OLDID",
    "text_lines":[
      "Rp1 berhasil diterima. ID transaksi: OLDID",
      "Rp500 berhasil diterima. ID transaksi: NEWID"
    ]
  }'
```

Expected jika ada transaksi `menunggu` Rp500:

```json
{
  "payment_verification": {
    "status": 200,
    "ok": true,
    "response": {
      "matched": true,
      "amount": 500,
      "status": "lunas"
    }
  }
}
```

Test langsung ke payment app:

```bash
curl -X POST http://127.0.0.1:8080/webhook/notifikasi \
  -H 'Content-Type: application/json' \
  --data-raw '{
    "package_name":"com.gojek.resto",
    "app_name":"GoFood Merchant",
    "title":"Pembayaran QRIS diterima!",
    "text":"Rp500 berhasil diterima. ID transaksi: NEWID",
    "text_lines":[]
  }'
```

---

## 11. Monitoring dan Log

Status service:

```bash
systemctl status payment-app --no-pager
systemctl status notif-webhook --no-pager
```

Log realtime:

```bash
journalctl -u payment-app -f
journalctl -u notif-webhook -f
```

Log file webhook:

```bash
tail -f /opt/notif-webhook/logs/notifications.log
tail -f /opt/notif-webhook/logs/transactions.log
tail -f /opt/notif-webhook/logs/errors.log
```

Cek port:

```bash
ss -ltnp | grep -E ':80|:8080'
```

Expected:

```text
0.0.0.0:80    node webhook
*:8080        payment app
```

---

## 12. Checklist Integrasi ke Project Lain

Gunakan checklist ini saat memindahkan sistem ke project lain.

### Payment App

- [ ] Salin logic generate QRIS dinamis.
- [ ] Simpan transaksi dengan field minimal: `id`, `amount`, `status`, `created_at`, `paid_at`.
- [ ] Buat endpoint status transaksi.
- [ ] Buat endpoint webhook pembayaran.
- [ ] Cocokkan nominal notifikasi dengan transaksi `menunggu`.
- [ ] Ubah status menjadi `lunas` jika cocok.
- [ ] Pastikan halaman payment polling status berkala.

### Webhook Listener

- [ ] Terima payload Android di `/webhook/notifikasi`.
- [ ] Parse `text`, `big_text`, dan `text_lines`.
- [ ] Pilih transaksi terbaru dari `text_lines`.
- [ ] Forward transaksi terpilih ke payment app.
- [ ] Simpan log raw payload untuk debugging.

### Android Listener

- [ ] Target package benar, misalnya `com.gojek.resto`.
- [ ] Webhook URL benar.
- [ ] Kirim `title`, `text`, `big_text`, `text_lines`, dan metadata notifikasi.
- [ ] Cek log Android jika response bukan HTTP 200.

---

## 13. Keterbatasan Versi Saat Ini

Versi saat ini masih memiliki beberapa batasan:

1. Data transaksi payment app masih **in-memory**.
   Jika service restart, transaksi pending hilang.

2. Matching masih berdasarkan **nominal**.
   Jangan membuat banyak transaksi `menunggu` dengan nominal sama dalam waktu bersamaan.

3. Window matching default adalah **1 jam**.
   Notifikasi yang masuk setelah itu tidak akan mencocokkan transaksi lama.

4. Node webhook menyimpan log file JSON lines, belum menggunakan database.

Rekomendasi produksi:

- Tambahkan SQLite/PostgreSQL untuk transaksi payment.
- Simpan `transaction_id` dari merchant agar notifikasi tidak diproses dua kali.
- Tambahkan halaman admin untuk melihat webhook log dan status verifikasi.
- Gunakan HTTPS jika server diakses dari luar jaringan lokal.

---

## 14. Troubleshooting

### Android response `404 Cannot POST /`

Android mengirim ke root `/`, sementara server belum punya route root.

Solusi:

```js
app.post("/", handleNotification);
```

Atau ubah URL Android ke:

```text
http://SERVER/webhook/notifikasi
```

### Payment response `matched:false`

Artinya webhook masuk, tapi payment app tidak menemukan transaksi pending dengan nominal yang sama.

Cek:

```bash
curl http://127.0.0.1:8080/
journalctl -u payment-app -n 50 --no-pager
```

Pastikan ada transaksi:

```text
Rp X -> menunggu
```

dan nominal notifikasi juga `Rp X`.

### Notifikasi berisi banyak transaksi lama

Gunakan `text_lines`, pilih transaksi terbaru. Jangan hanya mengambil field `text`, karena sering berisi transaksi pertama/lama.

### Service restart dan transaksi hilang

Karena data masih in-memory. Tambahkan database untuk produksi.

---

## 15. Flow Implementasi Singkat

1. Deploy payment app di port `8080`.
2. Deploy Node webhook di port `80`.
3. Set `PAYMENT_WEBHOOK_URL=http://127.0.0.1:8080/webhook/notifikasi`.
4. Set Android listener ke `http://SERVER/webhook/notifikasi`.
5. Buat QRIS dari payment app.
6. Bayar QRIS.
7. Android mengirim notifikasi.
8. Node memilih transaksi terbaru dari `text_lines`.
9. Node forward ke payment app.
10. Payment app mencocokkan nominal dan mengubah status menjadi `lunas`.

