package service

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type pendingReviewFile struct {
	io.ReadCloser
	revoke func()
}

func (f pendingReviewFile) Read(b []byte) (int, error) {
	n, err := f.ReadCloser.Read(b)
	f.revoke()
	return n, err
}

func TestPackageRevokedDuringFileRead(t *testing.T) {
	denied := errors.New("revoked")
	var authorization error
	file := pendingReviewFile{io.NopCloser(strings.NewReader("synthetic")), func() { authorization = denied }}
	r := protectedPackageReader{ReadCloser: file, authorize: func() error { return authorization }}
	var received strings.Builder
	if n, err := io.Copy(&received, &r); !errors.Is(err, denied) || n != 0 || received.Len() != 0 {
		t.Fatal("released bytes after revocation")
	}
}
