package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadNotificationPayloadAndroidListener(t *testing.T) {
	body := `{
		"package_name":"com.gojek.resto",
		"app_name":"GoFood Merchant",
		"title":"Pembayaran QRIS diterima!",
		"text":"Rp1.000 berhasil diterima. ID transaksi: TEST1000",
		"big_text":"Pembayaran QRIS diterima sebesar Rp1.000",
		"text_lines":["QRIS", "Rp1.000"]
	}`
	req := httptest.NewRequest("POST", "/wehbook/notifikasi", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	payload, text, err := readNotificationPayload(req)
	if err != nil {
		t.Fatalf("readNotificationPayload returned error: %v", err)
	}
	if payload.displayAppName() != "GoFood Merchant" {
		t.Fatalf("displayAppName() = %q", payload.displayAppName())
	}
	if payload.displayPackageName() != "com.gojek.resto" {
		t.Fatalf("displayPackageName() = %q", payload.displayPackageName())
	}
	if amount := extractRupiahAmount(text); amount != 1000 {
		t.Fatalf("extractRupiahAmount() = %d", amount)
	}
}

func TestExtractRupiahAmount(t *testing.T) {
	tests := map[string]int{
		"Rp250 berhasil diterima":        250,
		"Pembayaran IDR 12.500 masuk":    12500,
		"Nominal Rp1.000,00 telah masuk": 1000,
	}
	for text, want := range tests {
		if got := extractRupiahAmount(text); got != want {
			t.Fatalf("extractRupiahAmount(%q) = %d, want %d", text, got, want)
		}
	}
}
