package handlers

import "testing"

func TestAllowedAssetMIME(t *testing.T) {
	for _, value := range []string{"application/pdf", "image/jpeg", "image/png", "image/webp"} {
		if !allowedAssetMIME(value) {
			t.Errorf("expected %s to be allowed", value)
		}
	}
	for _, value := range []string{"text/html", "application/x-msdownload", "application/zip", "image/svg+xml", ""} {
		if allowedAssetMIME(value) {
			t.Errorf("expected %s to be rejected", value)
		}
	}
}
func TestSameMIME(t *testing.T) {
	if !sameMIME("image/png; charset=binary", "image/png") {
		t.Fatal("expected normalized MIME match")
	}
	if sameMIME("image/png", "image/jpeg") {
		t.Fatal("expected mismatched MIME to fail")
	}
}
