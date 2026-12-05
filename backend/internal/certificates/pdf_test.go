package certificates

import (
	"bytes"
	"testing"
	"time"
)

func TestRenderCertificatePDF(t *testing.T) {
	pdf := RenderCertificatePDF("CV-test1234", "Ada Lovelace", "Intro to Algorithms", time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC))
	if len(pdf) < 100 {
		t.Fatalf("pdf too small: %d", len(pdf))
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) {
		t.Fatalf("missing PDF header")
	}
	if !bytes.Contains(pdf, []byte("%%EOF")) {
		t.Fatalf("missing EOF marker")
	}
	if !bytes.Contains(pdf, []byte("Ada Lovelace")) {
		t.Fatalf("learner name missing from content")
	}
	if !bytes.Contains(pdf, []byte("CV-test1234")) {
		t.Fatalf("credential missing from content")
	}
}
