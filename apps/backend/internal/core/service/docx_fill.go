package service

// Deterministic DOCX merge for registration-form automation. The template is the OWNER-uploaded
// official form file; filling replaces {{FIELD_CODE}} tokens in the text parts with the matter's
// recorded values, byte-for-byte deterministically — no AI, no inference, no content generation
// (Luật AI 134/2025 Điều 11 keeps AI-assist out of scope by construction). Standard library
// only: a .docx is a zip of XML parts.

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"

	"leonx.me/matter-control/internal/core/domain/matter"
)

// formFieldExpr matches one contiguous merge token; the name deliberately avoids credential-like
// words (gosec G101 flags identifiers containing "token").
const formFieldExpr = `\{\{[A-Z0-9_]+\}\}`

var formTokenRe = regexp.MustCompile(formFieldExpr)

// isDocxTextPart reports whether a zip entry carries visible form text.
func isDocxTextPart(name string) bool {
	return name == "word/document.xml" ||
		(strings.HasPrefix(name, "word/header") && strings.HasSuffix(name, ".xml")) ||
		(strings.HasPrefix(name, "word/footer") && strings.HasSuffix(name, ".xml"))
}

// scanDocxTokens lists the merge tokens in the template's text parts, sorted and deduped. Tokens
// must be contiguous text: a token split across XML runs does not match and the leftover guard
// below rejects the file instead of silently under-filling.
func scanDocxTokens(raw []byte) ([]string, error) {
	in, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, rejected("invalid-template", "the template is not a readable .docx file")
	}
	seen := map[string]bool{}
	for _, f := range in.File {
		if !isDocxTextPart(f.Name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, rejected("invalid-template", "the template has an unreadable part")
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return nil, rejected("invalid-template", "the template has an unreadable part")
		}
		for _, tok := range formTokenRe.FindAllString(string(data), -1) {
			seen[strings.TrimSuffix(strings.TrimPrefix(tok, "{{"), "}}")] = true
		}
	}
	out := make([]string, 0, len(seen))
	for code := range seen {
		out = append(out, code)
	}
	sort.Strings(out)
	return out, nil
}

// fillDocx replaces every {{CODE}} token in the template's text parts with the recorded value
// (XML-escaped). It refuses under-filling: an unknown token, a missing value, or any leftover
// "{{" (split tokens included) is a rejection naming the problem, never a half-filled form.
func fillDocx(raw []byte, fields map[string]string) ([]byte, []string, error) {
	in, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, nil, rejected("invalid-template", "the template is not a readable .docx file")
	}
	used := map[string]bool{}
	var buf bytes.Buffer
	out := zip.NewWriter(&buf)
	for _, f := range in.File {
		rc, err := f.Open()
		if err != nil {
			return nil, nil, rejected("invalid-template", "the template has an unreadable part")
		}
		data, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			return nil, nil, rejected("invalid-template", "the template has an unreadable part")
		}
		if isDocxTextPart(f.Name) {
			var missing []string
			for _, tok := range formTokenRe.FindAllString(string(data), -1) {
				code := strings.TrimSuffix(strings.TrimPrefix(tok, "{{"), "}}")
				if v, ok := fields[code]; !ok || strings.TrimSpace(v) == "" {
					missing = append(missing, code)
				}
			}
			if len(missing) > 0 {
				sort.Strings(missing)
				return nil, nil, &matter.RejectedError{Code: "missing-fields", Message: strings.Join(missing, ", ")}
			}
			data = formTokenRe.ReplaceAllFunc(data, func(tok []byte) []byte {
				code := string(tok[2 : len(tok)-2])
				used[code] = true
				var escaped bytes.Buffer
				if err := xml.EscapeText(&escaped, []byte(fields[code])); err != nil {
					return tok
				}
				return escaped.Bytes()
			})
			if bytes.Contains(data, []byte("{{")) {
				return nil, nil, rejected("unfillable-template", "a merge field is split across formatting runs; fix the token in the template and re-register it")
			}
		}
		hdr := &zip.FileHeader{Name: f.Name, Method: zip.Deflate, Modified: f.Modified}
		entry, err := out.CreateHeader(hdr)
		if err != nil {
			return nil, nil, fmt.Errorf("rewrite template: %w", err)
		}
		if _, err := entry.Write(data); err != nil {
			return nil, nil, fmt.Errorf("rewrite template: %w", err)
		}
	}
	if err := out.Close(); err != nil {
		return nil, nil, fmt.Errorf("rewrite template: %w", err)
	}
	filled := make([]string, 0, len(used))
	for code := range used {
		filled = append(filled, code)
	}
	sort.Strings(filled)
	return buf.Bytes(), filled, nil
}
