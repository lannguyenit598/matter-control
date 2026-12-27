package productapi

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/google/uuid"
)

func uploadContract(t *testing.T, e *env, base, doc, content string) resp {
	t.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, err := w.Create("word/document.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = f.Write([]byte("<document><body><p>" + content + "</p></body></document>")); err != nil {
		t.Fatal(err)
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	return e.do("POST", base+"documents/"+doc+"/versions", "t-alice", map[string]string{"Idempotency-Key": uuid.Must(uuid.NewV7()).String(), "Content-Type": "application/vnd.openxmlformats-officedocument.wordprocessingml.document", "X-Filename": "lease.docx"}, b.String())
}
