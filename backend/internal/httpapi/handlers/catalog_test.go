package handlers

import "testing"

func TestSlugifyProducesStableLowercaseSlug(t *testing.T) {
	got := slugify("  Foundations of Go & APIs!  ")
	if got != "foundations-of-go-apis" {
		t.Fatalf("slugify() = %q", got)
	}
}

func TestValidContentAcceptsOnlyVersionedStructuredBlocks(t *testing.T) {
	good := map[string]any{"schemaVersion": float64(1), "blocks": []any{map[string]any{"id": "b1", "type": "paragraph", "text": "Hello"}}}
	if !validContent(good) {
		t.Fatal("expected valid versioned content to pass")
	}
	badVersion := map[string]any{"schemaVersion": float64(2), "blocks": []any{}}
	if validContent(badVersion) {
		t.Fatal("unknown content schema version must be rejected")
	}
	badBlock := map[string]any{"schemaVersion": float64(1), "blocks": []any{map[string]any{"type": "script", "text": "alert(1)"}}}
	if validContent(badBlock) {
		t.Fatal("unknown block type must be rejected")
	}
}

func TestValidExternalURLRequiresHTTPHost(t *testing.T) {
	for _, raw := range []string{"https://example.com/resource", "http://example.com/guide"} {
		if !validExternalURL(raw) {
			t.Fatalf("expected %q to be accepted", raw)
		}
	}
	for _, raw := range []string{"javascript:alert(1)", "https://", "//example.com", "file:///etc/passwd"} {
		if validExternalURL(raw) {
			t.Fatalf("expected %q to be rejected", raw)
		}
	}
}

func TestValidCourseInputKeepsCourseAccessFreeAndCertificatePriceConsistent(t *testing.T) {
	free := courseInput{Difficulty: "BEGINNER", CertificateMode: "FREE", CertificateCurrency: "KES"}
	if !validCourseInput(&free) {
		t.Fatal("valid free certificate configuration rejected")
	}
	paidWithoutPrice := courseInput{Difficulty: "BEGINNER", CertificateMode: "PAID", CertificateCurrency: "KES"}
	if validCourseInput(&paidWithoutPrice) {
		t.Fatal("paid certificate without positive price must be rejected")
	}
	invalidCurrency := courseInput{Difficulty: "BEGINNER", CertificateMode: "FREE", CertificateCurrency: "KSH"}
	if !validCourseInput(&invalidCurrency) {
		t.Fatal("ISO-style 3-letter currency should be accepted")
	}
}
