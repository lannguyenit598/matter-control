package service

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"leonx.me/matter-control/internal/core/domain/matter"
)

// buildTemplate builds a minimal .docx zip in memory: [Content_Types].xml + word/document.xml
// carrying the given body text inside a run.
func buildTemplate(t *testing.T, body string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, part := range []struct{ name, body string }{
		{"[Content_Types].xml", "<?xml version=\"1.0\" encoding=\"UTF-8\" standalone=\"yes\"?><Types/>"},
		{"word/document.xml", "<?xml version=\"1.0\"?><w:document><w:body><w:p><w:r><w:t>" + body + "</w:t></w:r></w:p></w:body></w:document>"},
	} {
		w, err := zw.Create(part.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(part.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func assertRejected(t *testing.T, err error, code string) {
	t.Helper()
	var re *matter.RejectedError
	if !errors.As(err, &re) || re.Code != code {
		t.Fatalf("want rejected %s, got %v", code, err)
	}
}

// docxText reads the output's word/document.xml so assertions run on XML, not compressed bytes.
func docxText(t *testing.T, raw []byte) string {
	t.Helper()
	in, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("unzip output: %v", err)
	}
	for _, f := range in.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open output part: %v", err)
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			t.Fatalf("read output part: %v", err)
		}
		return string(data)
	}
	t.Fatalf("output has no word/document.xml")
	return ""
}

// fillDocx replaces {{CODE}} tokens deterministically, XML-escapes values, and refuses any kind
// of under-filling: unknown token, missing value, or a token split across formatting runs.
func TestFillDocx(t *testing.T) {
	fields := map[string]string{
		"TEN_CONG_TY": `Công ty TNHH "Atlas" & Con`,
		"SO_NQ":       "12/2026",
	}
	filled, used, err := fillDocx(buildTemplate(t, "{{TEN_CONG_TY}} - nghị quyết {{SO_NQ}}"), fields)
	if err != nil {
		t.Fatalf("fill: %v", err)
	}
	text := docxText(t, filled)
	if !strings.Contains(text, `Công ty TNHH &#34;Atlas&#34; &amp; Con`) {
		t.Fatalf("values must be XML-escaped, got: %s", text)
	}
	if !strings.Contains(text, "12/2026") {
		t.Fatalf("plain value missing: %s", text)
	}
	if len(used) != 2 || used[0] != "SO_NQ" || used[1] != "TEN_CONG_TY" {
		t.Fatalf("used %v", used)
	}
	// Determinism: the same template + values produce byte-identical output.
	again, _, err := fillDocx(buildTemplate(t, "{{TEN_CONG_TY}} - nghị quyết {{SO_NQ}}"), fields)
	if err != nil || !bytes.Equal(filled, again) {
		t.Fatalf("fill is not deterministic")
	}
}

func TestFillDocxRejections(t *testing.T) {
	fields := map[string]string{"TEN_CONG_TY": "Công ty A"}
	if _, _, err := fillDocx(buildTemplate(t, "{{TEN_CONG_TY}} {{SO_NQ}}"), fields); true {
		assertRejected(t, err, "missing-fields")
	}
	if _, _, err := fillDocx(buildTemplate(t, "{{KHONG_BIET}}"), fields); true {
		assertRejected(t, err, "missing-fields")
	}
	// A token split across formatting runs never matches the regex; the leftover guard turns it
	// into a rejection instead of a silently under-filled form.
	if _, _, err := fillDocx(buildTemplate(t, "{{TEN"), fields); true {
		assertRejected(t, err, "unfillable-template")
	}
}

func TestScanDocxTokens(t *testing.T) {
	raw := buildTemplate(t, "B: {{SO_NQ}} A: {{TEN_CONG_TY}}")
	codes, err := scanDocxTokens(raw)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if len(codes) != 2 || codes[0] != "SO_NQ" || codes[1] != "TEN_CONG_TY" {
		t.Fatalf("tokens %v", codes)
	}
	if _, err := scanDocxTokens([]byte("not a zip")); err == nil {
		t.Fatalf("non-zip must be rejected")
	}
}
