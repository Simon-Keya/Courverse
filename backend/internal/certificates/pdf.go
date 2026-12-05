package certificates

import (
	"bytes"
	"fmt"
	"strings"
	"time"
)

// RenderCertificatePDF builds a minimal single-page PDF for a certificate.
// No external dependency — suitable for verification downloads.
func RenderCertificatePDF(cred, learnerName, courseTitle string, issuedAt time.Time) []byte {
	if strings.TrimSpace(learnerName) == "" {
		learnerName = "Learner"
	}
	if strings.TrimSpace(courseTitle) == "" {
		courseTitle = "Course"
	}
	title := "Certificate of Completion"
	subtitle := "Courverse"
	issued := issuedAt.UTC().Format("2 January 2006")

	// Escape PDF string literals
	esc := func(s string) string {
		s = strings.ReplaceAll(s, "\\", "\\\\")
		s = strings.ReplaceAll(s, "(", "\\(")
		s = strings.ReplaceAll(s, ")", "\\)")
		return s
	}

	content := fmt.Sprintf(`BT
/F1 28 Tf
150 720 Td
(%s) Tj
0 -36 Td
/F1 16 Tf
(%s) Tj
0 -48 Td
/F1 12 Tf
(This certifies that) Tj
0 -28 Td
/F1 20 Tf
(%s) Tj
0 -28 Td
/F1 12 Tf
(has successfully completed) Tj
0 -28 Td
/F1 16 Tf
(%s) Tj
0 -40 Td
/F1 11 Tf
(Credential: %s) Tj
0 -20 Td
(Issued: %s) Tj
0 -20 Td
(Verify at the Courverse public verification page) Tj
ET
`, esc(title), esc(subtitle), esc(learnerName), esc(courseTitle), esc(cred), esc(issued))

	objects := []string{
		"1 0 obj<< /Type /Catalog /Pages 2 0 R >>endobj\n",
		"2 0 obj<< /Type /Pages /Kids [3 0 R] /Count 1 >>endobj\n",
		"3 0 obj<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources<< /Font<< /F1 5 0 R >> >> >>endobj\n",
		fmt.Sprintf("4 0 obj<< /Length %d >>stream\n%s\nendstream\nendobj\n", len(content), content),
		"5 0 obj<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>endobj\n",
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = buf.Len()
		buf.WriteString(obj)
	}
	xrefStart := buf.Len()
	buf.WriteString(fmt.Sprintf("xref\n0 %d\n", len(objects)+1))
	buf.WriteString("0000000000 65535 f \n")
	for i := 1; i <= len(objects); i++ {
		buf.WriteString(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	buf.WriteString(fmt.Sprintf("trailer<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefStart))
	return buf.Bytes()
}
