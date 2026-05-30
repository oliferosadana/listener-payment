package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	qrisparser "github.com/DioSaputra28/qris-statis-to-dinamis/parser"
	qrcode "github.com/skip2/go-qrcode"
)

type app struct {
	mu              sync.RWMutex
	payments        map[string]Payment
	staticQRIS      string
	storeName       string
	apiKey          string
	fcmWorkerURL    string
	fcmWorkerAPIKey string
	publicBaseURL   string
}

type Payment struct {
	ID          string
	Customer    string
	Description string
	Amount      int
	DynamicQRIS string
	Status      string
	CreatedAt   time.Time
	PaidAt      *time.Time
}

type NotificationPayload struct {
	App              string   `json:"app"`
	AppName          string   `json:"app_name"`
	Package          string   `json:"package"`
	PackageName      string   `json:"package_name"`
	Title            string   `json:"title"`
	Message          string   `json:"message"`
	Text             string   `json:"text"`
	SubText          string   `json:"sub_text"`
	BigText          string   `json:"big_text"`
	TextLines        []string `json:"text_lines"`
	NotificationKey  string   `json:"notification_key"`
	Received         string   `json:"received_at"`
	Timestamp        string   `json:"timestamp"`
	PostTime         any      `json:"post_time"`
	NotificationWhen any      `json:"notification_when"`
}

func (p NotificationPayload) displayAppName() string {
	return firstNonEmpty(p.AppName, p.App, p.PackageName, p.Package)
}

func (p NotificationPayload) displayPackageName() string {
	return firstNonEmpty(p.PackageName, p.Package)
}

type FCMWorkerCredentialRequest struct {
	Name           string            `json:"name"`
	APIKey         string            `json:"api_key"`
	AppID          string            `json:"app_id"`
	ProjectID      string            `json:"project_id"`
	WebhookURL     string            `json:"webhook_url"`
	WebhookHeaders map[string]string `json:"webhook_headers"`
	Topics         []string          `json:"topics"`
}

type FCMWorkerCredentialResponse struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	WebhookURL  string            `json:"webhook_url"`
	Headers     map[string]string `json:"webhook_headers"`
	IsActive    bool              `json:"is_active"`
	IsListening bool              `json:"is_listening"`
}

type PageData struct {
	StoreName        string
	StaticQRIS       string
	Payments         []Payment
	Payment          Payment
	Error            string
	Notice           string
	FCMWorkerURL     string
	FCMWorkerReady   bool
	PublicWebhookURL string
}

var indexTemplate = template.Must(template.New("index").Funcs(template.FuncMap{
	"rupiah": formatRupiah,
}).Parse(`<!doctype html>
<html lang="id">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>{{.StoreName}} - Pembayaran QRIS</title>
	<style>
		:root { color-scheme: light; --ink:#17201b; --muted:#68746f; --line:#e1e5de; --accent:#00a884; --accent-dark:#07846b; --hot:#ff6b35; --gold:#f7b731; --bg:#f5f7f2; --panel:#ffffff; --warn:#b42318; --shadow:0 18px 50px rgba(20,32,26,.12); }
		* { box-sizing: border-box; }
		body { margin:0; font-family: Inter, Arial, sans-serif; background:linear-gradient(180deg,#fff8ed 0,#f5f7f2 360px); color:var(--ink); }
		header { background:#11241f; color:#fff; padding:30px 24px 46px; position:relative; overflow:hidden; }
		header:after { content:""; position:absolute; inset:auto -10% -42px -10%; height:90px; background:#f5f7f2; transform:skewY(-2deg); }
		.hero { width:min(1080px,100%); margin:0 auto; position:relative; z-index:1; display:grid; grid-template-columns:1.2fr .8fr; gap:24px; align-items:end; }
		.eyebrow { display:inline-flex; width:max-content; background:rgba(255,255,255,.14); border:1px solid rgba(255,255,255,.18); color:#d9fff3; border-radius:999px; padding:7px 11px; font-size:12px; font-weight:800; text-transform:uppercase; }
		header h1 { margin:14px 0 8px; font-size:clamp(30px, 5vw, 56px); line-height:1; letter-spacing:0; }
		header p { margin:0; color:#d5e4df; font-size:16px; max-width:620px; }
		.promo-card { background:#fff; color:var(--ink); border-radius:8px; padding:16px; box-shadow:var(--shadow); border:1px solid rgba(255,255,255,.65); }
		.promo-card strong { display:block; font-size:30px; line-height:1; color:var(--hot); margin:4px 0; }
		.promo-card span { color:var(--muted); font-size:13px; }
		main { width:min(1080px, 100%); margin:-20px auto 0; padding:24px; display:grid; grid-template-columns: 1fr 1fr; gap:20px; position:relative; z-index:2; }
		.full { grid-column:1 / -1; }
		section { background:rgba(255,255,255,.94); border:1px solid var(--line); border-radius:8px; padding:20px; box-shadow:0 10px 30px rgba(23,32,27,.06); }
		h2 { margin:0 0 14px; font-size:20px; }
		label { display:block; margin:12px 0 6px; font-weight:700; font-size:14px; }
		input, textarea { width:100%; border:1px solid var(--line); border-radius:8px; padding:12px 13px; font:inherit; background:#fff; color:var(--ink); outline:none; }
		input:focus, textarea:focus { border-color:var(--accent); box-shadow:0 0 0 3px rgba(0,168,132,.14); }
		textarea { min-height:120px; resize:vertical; font-family: Consolas, monospace; font-size:13px; }
		button, .button { display:inline-flex; align-items:center; justify-content:center; min-height:44px; border:0; border-radius:8px; background:var(--accent); color:#fff; padding:0 16px; font-weight:800; text-decoration:none; cursor:pointer; box-shadow:0 10px 22px rgba(0,168,132,.22); }
		button:hover, .button:hover { background:var(--accent-dark); }
		.error { background:#fff0ed; border:1px solid #ffd0c8; color:var(--warn); padding:10px 12px; border-radius:6px; margin-bottom:12px; }
		.notice { background:#ecfdf3; border:1px solid #b7ebc6; color:#17603a; padding:10px 12px; border-radius:6px; margin-bottom:12px; }
		.muted { color:var(--muted); font-size:13px; }
		.config-grid { display:grid; grid-template-columns:1fr 1fr; gap:12px; }
		table { width:100%; border-collapse:separate; border-spacing:0 8px; font-size:14px; }
		th, td { text-align:left; padding:12px 10px; border-bottom:0; vertical-align:top; background:#fbfcfa; }
		td:first-child { border-radius:8px 0 0 8px; }
		td:last-child { border-radius:0 8px 8px 0; }
		th { color:var(--muted); font-size:12px; text-transform:uppercase; }
		.status { display:inline-block; border-radius:999px; padding:5px 9px; background:#fff3d8; color:#875400; font-size:12px; font-weight:800; }
		.status.lunas { background:#dff8e9; color:#17603a; }
		.actions { margin-top:14px; display:flex; gap:10px; flex-wrap:wrap; }
		.qr { display:grid; place-items:center; padding:16px; background:#fff; border:1px solid var(--line); border-radius:8px; }
		.qr img { width:min(340px, 100%); height:auto; image-rendering:pixelated; }
		.amount { font-size:28px; font-weight:800; margin:8px 0; }
		.code { overflow-wrap:anywhere; font-family:Consolas, monospace; font-size:12px; color:#34423d; background:#f3f5f1; padding:10px; border-radius:6px; }
		@media (max-width: 820px) { .hero, main, .config-grid { grid-template-columns:1fr; } main { padding:16px; margin-top:-12px; } header { padding:22px 16px 36px; } .promo-card strong { font-size:26px; } }
	</style>
</head>
<body>
<header>
	<div class="hero">
		<div>
			<div class="eyebrow">QRIS otomatis</div>
			<h1>{{.StoreName}}</h1>
			<p>Generate QRIS, terima notifikasi GoFood Merchant, dan status pembayaran berubah otomatis saat nominal cocok.</p>
		</div>
		<div class="promo-card">
			<span>Mode promo cepat</span>
			<strong>Scan. Bayar. Lunas.</strong>
			<span>Pantau transaksi masuk langsung dari halaman ini.</span>
		</div>
	</div>
</header>
<main>
	{{if .Notice}}<section class="full"><div class="notice">{{.Notice}}</div></section>{{end}}
	<section>
		<h2>Buat Pembayaran</h2>
		{{if .Error}}<div class="error">{{.Error}}</div>{{end}}
		<form method="post" action="/payments">
			<label for="customer">Nama pelanggan</label>
			<input id="customer" name="customer" placeholder="Contoh: Andi" autocomplete="name">
			<label for="description">Keterangan</label>
			<input id="description" name="description" placeholder="Contoh: Pesanan #1001">
			<label for="amount">Nominal rupiah</label>
			<input id="amount" name="amount" type="number" min="1" step="1" required placeholder="50000">
			<label for="static_qris">QRIS statis merchant</label>
			<textarea id="static_qris" name="static_qris" required placeholder="Tempel string QRIS statis di sini">{{.StaticQRIS}}</textarea>
			<p class="muted">Untuk produksi, isi env <code>STATIC_QRIS</code> agar QRIS merchant tidak perlu ditempel ulang.</p>
			<div class="actions"><button type="submit">Generate QRIS</button></div>
		</form>
	</section>
	<section>
		<h2>Transaksi Terakhir</h2>
		{{if .Payments}}
		<table>
			<thead><tr><th>ID</th><th>Nominal</th><th>Status</th><th></th></tr></thead>
			<tbody>
			{{range .Payments}}
				<tr>
					<td>{{.ID}}<br><span class="muted">{{.Description}}</span></td>
					<td>{{rupiah .Amount}}</td>
					<td><span class="status">{{.Status}}</span></td>
					<td><a href="/payments/{{.ID}}">Lihat</a></td>
				</tr>
			{{end}}
			</tbody>
		</table>
		{{else}}
		<p class="muted">Belum ada transaksi.</p>
		{{end}}
	</section>
	<section class="full">
		<h2>Integrasi FCM Worker</h2>
		{{if .FCMWorkerReady}}
		<form method="post" action="/fcm-worker/credentials">
			<div class="config-grid">
				<div>
					<label for="fcm_name">Nama credential</label>
					<input id="fcm_name" name="name" value="QRIS Notification" required>
				</div>
				<div>
					<label for="fcm_project_id">Firebase Project ID</label>
					<input id="fcm_project_id" name="project_id" placeholder="contoh-project" required>
				</div>
				<div>
					<label for="fcm_api_key">Firebase API key</label>
					<input id="fcm_api_key" name="api_key" placeholder="AIza..." required>
				</div>
				<div>
					<label for="fcm_app_id">Firebase App ID</label>
					<input id="fcm_app_id" name="app_id" placeholder="1:123456789:android:abc123" required>
				</div>
			</div>
			<label for="fcm_topics">Topics</label>
			<input id="fcm_topics" name="topics" placeholder="notifications,qris">
			<p class="muted">Worker: <code>{{.FCMWorkerURL}}</code></p>
			<p class="muted">Webhook pembayaran: <code>{{.PublicWebhookURL}}</code></p>
			<div class="actions"><button type="submit">Buat Credential di FCM Worker</button></div>
		</form>
		{{else}}
		<p class="muted">Isi <code>FCM_WORKER_URL</code>, <code>FCM_WORKER_API_KEY</code>, dan <code>PUBLIC_BASE_URL</code> di .env untuk mengaktifkan registrasi credential otomatis.</p>
		{{end}}
	</section>
</main>
</body>
</html>`))

var paymentTemplate = template.Must(template.New("payment").Funcs(template.FuncMap{
	"rupiah": formatRupiah,
}).Parse(`<!doctype html>
<html lang="id">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>Pembayaran {{.Payment.ID}}</title>
	<style>
		:root { --ink:#17201b; --muted:#68746f; --line:#e1e5de; --accent:#00a884; --accent-dark:#07846b; --hot:#ff6b35; --bg:#f5f7f2; --panel:#ffffff; }
		* { box-sizing:border-box; }
		body { margin:0; font-family:Inter, Arial, sans-serif; background:linear-gradient(180deg,#11241f 0,#11241f 260px,#f5f7f2 260px); color:var(--ink); }
		main { width:min(780px, 100%); margin:0 auto; padding:24px; }
		section { background:var(--panel); border:1px solid var(--line); border-radius:8px; padding:22px; box-shadow:0 22px 60px rgba(17,36,31,.18); }
		.topline { color:#cfe4dc; margin:8px 0 16px; font-size:13px; font-weight:800; text-transform:uppercase; }
		h1 { margin:0 0 6px; font-size:clamp(28px, 5vw, 44px); color:#fff; letter-spacing:0; }
		.hero-copy { color:#d8e6e1; margin:0 0 20px; }
		.muted { color:var(--muted); font-size:14px; }
		.payment-head { display:flex; justify-content:space-between; gap:14px; align-items:start; margin-bottom:16px; }
		.amount { font-size:clamp(38px, 8vw, 64px); font-weight:900; margin:8px 0 2px; letter-spacing:0; color:var(--hot); }
		.qr { display:grid; place-items:center; margin:18px 0; padding:18px; background:#fffaf2; border:1px solid #f2dfbe; border-radius:8px; }
		.qr img { width:min(430px, 100%); height:auto; image-rendering:pixelated; }
		.code { overflow-wrap:anywhere; font-family:Consolas, monospace; font-size:12px; color:#34423d; background:#f3f5f1; padding:10px; border-radius:6px; max-height:92px; overflow:auto; }
		.status { display:inline-block; border-radius:999px; padding:7px 11px; background:#fff3d8; color:#875400; font-size:12px; font-weight:900; text-transform:uppercase; }
		.status.lunas { background:#dff8e9; color:#17603a; }
		.actions { display:flex; gap:10px; flex-wrap:wrap; margin-top:16px; }
		button, .button { min-height:44px; border:0; border-radius:8px; background:var(--accent); color:#fff; padding:11px 15px; font-weight:800; text-decoration:none; cursor:pointer; box-shadow:0 10px 22px rgba(0,168,132,.22); }
		.secondary { background:#31413c; }
		@media (max-width: 640px) { main { padding:16px; } }
	</style>
</head>
<body>
<main>
	<div class="topline">QRIS dinamis siap discan</div>
	<h1>Pembayaran {{.Payment.ID}}</h1>
	<p class="hero-copy">Status akan berubah otomatis saat notifikasi QRIS masuk dan nominal cocok.</p>
	<section>
		<div class="payment-head">
			<div>
				<div class="muted">{{.Payment.Description}} {{if .Payment.Customer}}untuk {{.Payment.Customer}}{{end}}</div>
				<div class="amount">{{rupiah .Payment.Amount}}</div>
			</div>
			<div><span id="payment-status" class="status {{.Payment.Status}}">{{.Payment.Status}}</span></div>
		</div>
		<div class="qr"><img src="/payments/{{.Payment.ID}}/qr.png" alt="QRIS dinamis untuk pembayaran {{.Payment.ID}}"></div>
		<div class="code">{{.Payment.DynamicQRIS}}</div>
		<div class="actions">
			<a class="button secondary" href="/">Kembali</a>
			<form method="post" action="/payments/{{.Payment.ID}}/paid"><button type="submit">Tandai Lunas</button></form>
		</div>
	</section>
</main>
<script>
const paymentId = "{{.Payment.ID}}";
const statusEl = document.getElementById("payment-status");
async function refreshStatus() {
	try {
		const response = await fetch("/payments/" + paymentId + "/status", { cache: "no-store" });
		if (!response.ok) return;
		const data = await response.json();
		statusEl.textContent = data.status;
		statusEl.className = "status " + data.status;
		if (data.status === "lunas") {
			clearInterval(statusTimer);
		}
	} catch (_) {}
}
const statusTimer = setInterval(refreshStatus, 3000);
</script>
</body>
</html>`))

func main() {
	loadEnvFile(".env")

	a := &app{
		payments:        make(map[string]Payment),
		staticQRIS:      strings.TrimSpace(os.Getenv("STATIC_QRIS")),
		storeName:       getenv("STORE_NAME", "Toko Demo QRIS"),
		apiKey:          getenv("LISTENER_API_KEY", "bayarmasuk-demo-key"),
		fcmWorkerURL:    strings.TrimRight(getenv("FCM_WORKER_URL", "http://192.168.18.102:3000"), "/"),
		fcmWorkerAPIKey: strings.TrimSpace(os.Getenv("FCM_WORKER_API_KEY")),
		publicBaseURL:   strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/"),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/payments", a.handleCreatePayment)
	mux.HandleFunc("/payments/", a.handlePaymentRoutes)
	mux.HandleFunc("/fcm-worker/credentials", a.handleCreateFCMWorkerCredential)
	mux.HandleFunc("/api/notifications", a.handleAuthenticatedNotification)
	mux.HandleFunc("/wehbook/notifikasi", a.handleNotification)
	mux.HandleFunc("/webhook/notifikasi", a.handleNotification)

	port := getenv("PORT", "8080")
	log.Printf("server berjalan di http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func (a *app) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method tidak didukung", http.StatusMethodNotAllowed)
		return
	}
	a.renderIndex(w, "")
}

func (a *app) handleCreatePayment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method tidak didukung", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		a.renderIndex(w, "Form tidak valid.")
		return
	}

	amount, err := strconv.Atoi(strings.TrimSpace(r.FormValue("amount")))
	if err != nil || amount <= 0 {
		a.renderIndex(w, "Nominal harus berupa angka rupiah lebih dari 0.")
		return
	}

	staticQRIS := strings.TrimSpace(r.FormValue("static_qris"))
	if staticQRIS == "" {
		a.renderIndex(w, "QRIS statis wajib diisi.")
		return
	}

	p := qrisparser.New()
	if err := p.ParseQris(staticQRIS, strconv.Itoa(amount)); err != nil {
		a.renderIndex(w, "Gagal membuat QRIS dinamis: "+err.Error())
		return
	}

	payment := Payment{
		ID:          newID(),
		Customer:    strings.TrimSpace(r.FormValue("customer")),
		Description: firstNonEmpty(strings.TrimSpace(r.FormValue("description")), "Pembayaran QRIS"),
		Amount:      amount,
		DynamicQRIS: p.QRIS,
		Status:      "menunggu",
		CreatedAt:   time.Now(),
	}

	a.mu.Lock()
	a.payments[payment.ID] = payment
	a.mu.Unlock()

	http.Redirect(w, r, "/payments/"+payment.ID, http.StatusSeeOther)
}

func (a *app) handleCreateFCMWorkerCredential(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method tidak didukung", http.StatusMethodNotAllowed)
		return
	}
	if !a.fcmWorkerReady() {
		a.renderIndex(w, "Konfigurasi FCM Worker belum lengkap. Isi FCM_WORKER_URL, FCM_WORKER_API_KEY, dan PUBLIC_BASE_URL di .env.")
		return
	}
	if err := r.ParseForm(); err != nil {
		a.renderIndex(w, "Form FCM Worker tidak valid.")
		return
	}

	req := FCMWorkerCredentialRequest{
		Name:       firstNonEmpty(strings.TrimSpace(r.FormValue("name")), "QRIS Notification"),
		APIKey:     strings.TrimSpace(r.FormValue("api_key")),
		AppID:      strings.TrimSpace(r.FormValue("app_id")),
		ProjectID:  strings.TrimSpace(r.FormValue("project_id")),
		WebhookURL: a.publicWebhookURL(),
		WebhookHeaders: map[string]string{
			"X-API-Key": a.apiKey,
		},
		Topics: splitCSV(r.FormValue("topics")),
	}
	if req.APIKey == "" || req.AppID == "" || req.ProjectID == "" {
		a.renderIndex(w, "Firebase API key, App ID, dan Project ID wajib diisi.")
		return
	}

	created, err := a.createFCMWorkerCredential(r.Context(), req)
	if err != nil {
		a.renderIndex(w, "Gagal membuat credential FCM Worker: "+err.Error())
		return
	}
	a.renderIndexNotice(w, fmt.Sprintf("Credential FCM Worker dibuat: %s (%s). Webhook: %s", created.Name, created.ID, req.WebhookURL))
}

func (a *app) handlePaymentRoutes(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/payments/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}

	id := parts[0]
	if len(parts) == 1 && r.Method == http.MethodGet {
		a.renderPayment(w, id)
		return
	}
	if len(parts) == 2 && parts[1] == "qr.png" && r.Method == http.MethodGet {
		a.renderQR(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "status" && r.Method == http.MethodGet {
		a.renderStatus(w, r, id)
		return
	}
	if len(parts) == 2 && parts[1] == "paid" && r.Method == http.MethodPost {
		a.markPaid(w, r, id)
		return
	}

	http.NotFound(w, r)
}

func (a *app) renderIndex(w http.ResponseWriter, message string) {
	data := PageData{
		StoreName:        a.storeName,
		StaticQRIS:       a.staticQRIS,
		Payments:         a.latestPayments(),
		Error:            message,
		FCMWorkerURL:     a.fcmWorkerURL,
		FCMWorkerReady:   a.fcmWorkerReady(),
		PublicWebhookURL: a.publicWebhookURL(),
	}
	if err := indexTemplate.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a *app) renderIndexNotice(w http.ResponseWriter, message string) {
	data := PageData{
		StoreName:        a.storeName,
		StaticQRIS:       a.staticQRIS,
		Payments:         a.latestPayments(),
		Notice:           message,
		FCMWorkerURL:     a.fcmWorkerURL,
		FCMWorkerReady:   a.fcmWorkerReady(),
		PublicWebhookURL: a.publicWebhookURL(),
	}
	if err := indexTemplate.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a *app) renderPayment(w http.ResponseWriter, id string) {
	payment, ok := a.getPayment(id)
	if !ok {
		http.NotFound(w, nil)
		return
	}
	data := PageData{StoreName: a.storeName, Payment: payment}
	if err := paymentTemplate.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (a *app) renderQR(w http.ResponseWriter, r *http.Request, id string) {
	payment, ok := a.getPayment(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	png, err := qrcode.Encode(payment.DynamicQRIS, qrcode.Medium, 512)
	if err != nil {
		http.Error(w, "gagal membuat QR code", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	http.ServeContent(w, r, id+".png", payment.CreatedAt, bytes.NewReader(png))
}

func (a *app) markPaid(w http.ResponseWriter, r *http.Request, id string) {
	a.mu.Lock()
	payment, ok := a.payments[id]
	if ok {
		now := time.Now()
		payment.Status = "lunas"
		payment.PaidAt = &now
		a.payments[id] = payment
	}
	a.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, "/payments/"+id, http.StatusSeeOther)
}

func (a *app) renderStatus(w http.ResponseWriter, r *http.Request, id string) {
	payment, ok := a.getPayment(id)
	if !ok {
		http.NotFound(w, r)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"id":     payment.ID,
		"amount": payment.Amount,
		"status": payment.Status,
	})
}

func (a *app) handleAuthenticatedNotification(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method tidak didukung", http.StatusMethodNotAllowed)
		return
	}
	if !a.validAPIKey(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "api key tidak valid"})
		return
	}
	a.processNotification(w, r)
}

func (a *app) handleNotification(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method tidak didukung", http.StatusMethodNotAllowed)
		return
	}
	a.processNotification(w, r)
}

func (a *app) processNotification(w http.ResponseWriter, r *http.Request) {
	payload, text, err := readNotificationPayload(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	amount := extractRupiahAmount(text)
	appName := payload.displayAppName()
	if amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "nominal rupiah tidak ditemukan di notifikasi"})
		return
	}

	payment, ok := a.markMatchingPaymentPaid(amount)
	if !ok {
		log.Printf("notifikasi belum cocok: app=%q title=%q amount=%d text=%q", appName, payload.Title, amount, text)
		writeJSON(w, http.StatusAccepted, map[string]any{
			"matched": false,
			"success": true,
			"amount":  amount,
			"message": "notifikasi diterima, tapi tidak ada transaksi menunggu dengan nominal ini",
		})
		return
	}

	log.Printf("pembayaran lunas dari notifikasi: id=%s amount=%d app=%q title=%q", payment.ID, amount, appName, payload.Title)
	writeJSON(w, http.StatusOK, map[string]any{
		"matched":    true,
		"success":    true,
		"message":    "Notification received",
		"payment_id": payment.ID,
		"amount":     payment.Amount,
		"status":     payment.Status,
	})
}

func (a *app) validAPIKey(r *http.Request) bool {
	token := strings.TrimSpace(r.Header.Get("X-API-Key"))
	if token == "" {
		token = strings.TrimSpace(r.Header.Get("X-Listener-Token"))
	}
	if token == "" {
		token = strings.TrimSpace(r.URL.Query().Get("api_key"))
	}
	return token != "" && token == a.apiKey
}

func (a *app) markMatchingPaymentPaid(amount int) (Payment, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	var matched Payment
	found := false
	for _, payment := range a.payments {
		if payment.Status != "menunggu" || payment.Amount != amount {
			continue
		}
		if time.Since(payment.CreatedAt) > time.Hour {
			continue
		}
		if !found || payment.CreatedAt.After(matched.CreatedAt) {
			matched = payment
			found = true
		}
	}
	if !found {
		return Payment{}, false
	}

	now := time.Now()
	matched.Status = "lunas"
	matched.PaidAt = &now
	a.payments[matched.ID] = matched
	return matched, true
}

func (a *app) createFCMWorkerCredential(ctx context.Context, req FCMWorkerCredentialRequest) (FCMWorkerCredentialResponse, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return FCMWorkerCredentialResponse{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, a.fcmWorkerURL+"/api/credentials", bytes.NewReader(body))
	if err != nil {
		return FCMWorkerCredentialResponse{}, err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-API-Key", a.fcmWorkerAPIKey)

	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return FCMWorkerCredentialResponse{}, err
	}
	defer response.Body.Close()

	var created FCMWorkerCredentialResponse
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var errPayload map[string]any
		_ = json.NewDecoder(response.Body).Decode(&errPayload)
		return created, fmt.Errorf("FCM Worker HTTP %d: %v", response.StatusCode, errPayload)
	}
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		return created, fmt.Errorf("response FCM Worker tidak valid: %w", err)
	}
	return created, nil
}

func (a *app) fcmWorkerReady() bool {
	return a.fcmWorkerURL != "" && a.fcmWorkerAPIKey != "" && a.publicBaseURL != ""
}

func (a *app) publicWebhookURL() string {
	if a.publicBaseURL == "" {
		return ""
	}
	return a.publicBaseURL + "/api/notifications"
}

func (a *app) getPayment(id string) (Payment, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	payment, ok := a.payments[id]
	return payment, ok
}

func (a *app) latestPayments() []Payment {
	a.mu.RLock()
	defer a.mu.RUnlock()

	items := make([]Payment, 0, len(a.payments))
	for _, payment := range a.payments {
		items = append(items, payment)
	}
	for i := 0; i < len(items)-1; i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].CreatedAt.After(items[i].CreatedAt) {
				items[i], items[j] = items[j], items[i]
			}
		}
	}
	if len(items) > 10 {
		return items[:10]
	}
	return items
}

func readNotificationPayload(r *http.Request) (NotificationPayload, string, error) {
	var payload NotificationPayload
	var jsonPayload map[string]any
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.Contains(contentType, "application/json") {
		if err := json.NewDecoder(r.Body).Decode(&jsonPayload); err != nil {
			return payload, "", fmt.Errorf("payload JSON tidak valid")
		}
		raw, _ := json.Marshal(jsonPayload)
		_ = json.Unmarshal(raw, &payload)
	} else {
		if err := r.ParseForm(); err != nil {
			return payload, "", fmt.Errorf("payload form tidak valid")
		}
		payload = NotificationPayload{
			App:             firstNonEmpty(r.FormValue("app"), r.FormValue("application"), r.FormValue("package"), r.FormValue("package_name")),
			AppName:         r.FormValue("app_name"),
			Package:         r.FormValue("package"),
			PackageName:     r.FormValue("package_name"),
			Title:           r.FormValue("title"),
			Message:         firstNonEmpty(r.FormValue("message"), r.FormValue("body")),
			Text:            firstNonEmpty(r.FormValue("text"), r.FormValue("content")),
			SubText:         r.FormValue("sub_text"),
			BigText:         r.FormValue("big_text"),
			TextLines:       splitLinesForm(r.FormValue("text_lines")),
			NotificationKey: r.FormValue("notification_key"),
			Received:        r.FormValue("received_at"),
			Timestamp:       r.FormValue("timestamp"),
		}
	}

	parts := []string{
		payload.App,
		payload.AppName,
		payload.Package,
		payload.PackageName,
		payload.Title,
		payload.Message,
		payload.Text,
		payload.SubText,
		payload.BigText,
		strings.Join(payload.TextLines, " "),
		payload.NotificationKey,
		payload.Received,
		payload.Timestamp,
	}
	collectJSONStrings(jsonPayload, &parts)
	text := strings.TrimSpace(strings.Join(parts, " "))
	if text == "" {
		return payload, "", fmt.Errorf("isi notifikasi kosong")
	}
	return payload, text, nil
}

func collectJSONStrings(value any, parts *[]string) {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			*parts = append(*parts, key)
			collectJSONStrings(item, parts)
		}
	case []any:
		for _, item := range v {
			collectJSONStrings(item, parts)
		}
	case string:
		*parts = append(*parts, v)
	case float64:
		*parts = append(*parts, strconv.FormatFloat(v, 'f', -1, 64))
	case bool:
		*parts = append(*parts, strconv.FormatBool(v))
	}
}

func extractRupiahAmount(text string) int {
	re := regexp.MustCompile(`(?i)(?:rp|idr)\s*([0-9][0-9.,]*)`)
	matches := re.FindStringSubmatch(text)
	if len(matches) < 2 {
		return 0
	}

	amountText := matches[1]
	if comma := strings.LastIndex(amountText, ","); comma >= 0 && len(amountText)-comma <= 3 {
		amountText = amountText[:comma]
	}

	var digits strings.Builder
	for _, r := range amountText {
		if r >= '0' && r <= '9' {
			digits.WriteRune(r)
		}
	}
	if digits.Len() == 0 {
		return 0
	}
	amount, _ := strconv.Atoi(digits.String())
	return amount
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("gagal menulis JSON response: %v", err)
	}
}

func newID() string {
	var b [4]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return strings.ToUpper(hex.EncodeToString(b[:]))
}

func formatRupiah(amount int) string {
	s := strconv.Itoa(amount)
	var out []byte
	for i, c := range reverse(s) {
		if i > 0 && i%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	return "Rp " + reverse(string(out))
}

func reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

func getenv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item != "" {
			items = append(items, item)
		}
	}
	return items
}

func splitLinesForm(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	if strings.HasPrefix(value, "[") {
		var lines []string
		if err := json.Unmarshal([]byte(value), &lines); err == nil {
			return lines
		}
	}
	return strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '|'
	})
}

func loadEnvFile(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if key != "" && os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}
