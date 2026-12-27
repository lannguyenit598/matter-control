package service

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func leaseDoc(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for name, body := range parts {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = f.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestInspectContractParts(t *testing.T) {
	body := "<w:document xmlns:w='http://schemas.openxmlformats.org/wordprocessingml/2006/main'><w:body><w:tbl><w:tr><w:tc><w:p><w:del><w:delText>signing</w:delText></w:del><w:ins><w:t>handover</w:t></w:ins></w:p></w:tc></w:tr></w:tbl></w:body></w:document>"
	data := leaseDoc(t, map[string]string{"word/document.xml": body, "word/comments.xml": "<comments><p><t>[N</t><t>B] internal</t></p></comments>", "word/footnotes.xml": "<footnotes><p><t>123456789012</t></p></footnotes>"})
	v, err := InspectContract(t.Context(), data)
	if err != nil || !v.Tracked || len(v.Internal) != 1 || len(v.Personal) != 1 || len(v.Paragraphs) != 3 || !strings.Contains(v.Paragraphs["word/document.xml#1"], "handover") {
		t.Fatalf("%+v %v", v, err)
	}
	for _, bad := range [][]byte{[]byte("broken"), leaseDoc(t, map[string]string{}), leaseDoc(t, map[string]string{"word/document.xml": "<bad>"}), leaseDoc(t, map[string]string{"word/document.xml": body, "word/_rels/document.xml.rels": "<Relationships><Relationship TargetMode='External'/></Relationships>"}), leaseDoc(t, map[string]string{"word/document.xml": strings.Repeat("x", 8<<20+1)})} {
		if _, err := InspectContract(t.Context(), bad); err == nil {
			t.Fatal("unsafe input accepted")
		}
	}
}

func TestInspectionIncompleteContent(t *testing.T) {
	body := "<document><body><p><rPrChange/><t>Clause</t></p></body></document>"
	inspection, err := InspectContract(t.Context(), leaseDoc(t, map[string]string{"word/document.xml": body}))
	if err != nil || inspection.Tracked {
		t.Fatal("formatting alone was treated as a text edit")
	}
	broken := leaseDoc(t, map[string]string{"word/document.xml": body, "word/media/raw": strings.Repeat("x", 5<<20), "word/media/raw2": strings.Repeat("x", 5<<20)})
	if _, err := InspectContract(t.Context(), broken); err == nil {
		t.Fatal("total expansion budget bypassed")
	}
	sheet := leaseDoc(t, map[string]string{"xl/workbook.xml": "<workbook/>", "xl/worksheets/sheet1.xml": "<worksheet><row><c><v>123456789012</v></c></row></worksheet>", "xl/sharedStrings.xml": "<sst><si><t>[NB] internal</t></si></sst>"})
	v, err := inspectOffice(t.Context(), sheet, true)
	if err != nil || len(v.Uninspected) == 0 || len(v.Internal) != 1 || len(v.Personal) != 1 {
		t.Fatal("spreadsheet needs a manual check", err)
	}
}
