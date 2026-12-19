package media_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/artsgoz/artsgoz-backend/internal/media"
)

type fakeObjectWriter struct {
	bytes.Buffer
	closeErr error
	closed   bool
}

func (w *fakeObjectWriter) Close() error {
	w.closed = true
	return w.closeErr
}

func TestGCSStorageProviderUploadsAndReturnsPublicURL(t *testing.T) {
	writer := &fakeObjectWriter{}
	var gotBucket, gotObject, gotType string
	provider := media.NewGCSStorageProviderWithWriter("assets-bucket", func(_ context.Context, bucket, object, contentType string) io.WriteCloser {
		gotBucket, gotObject, gotType = bucket, object, contentType
		return writer
	})

	url, err := provider.Upload(context.Background(), "articles/2026/12/a.webp", []byte("data"), "image/webp")
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}
	if gotBucket != "assets-bucket" || gotObject != "articles/2026/12/a.webp" || gotType != "image/webp" {
		t.Fatalf("writer opened with bucket=%q object=%q type=%q", gotBucket, gotObject, gotType)
	}
	if writer.String() != "data" || !writer.closed {
		t.Fatalf("object not written and closed: body=%q closed=%v", writer.String(), writer.closed)
	}
	if want := "https://storage.googleapis.com/assets-bucket/articles/2026/12/a.webp"; url != want {
		t.Fatalf("url = %q, want %q", url, want)
	}
}

func TestGCSStorageProviderReportsFinalizeError(t *testing.T) {
	provider := media.NewGCSStorageProviderWithWriter("b", func(context.Context, string, string, string) io.WriteCloser {
		return &fakeObjectWriter{closeErr: errors.New("permission denied")}
	})
	if _, err := provider.Upload(context.Background(), "a.png", []byte("x"), "image/png"); err == nil {
		t.Fatal("Upload() error = nil, want finalize error")
	}
}

func TestStorageProvidersRejectPathTraversal(t *testing.T) {
	var gotObject string
	provider := media.NewGCSStorageProviderWithWriter("b", func(_ context.Context, _, object, _ string) io.WriteCloser {
		gotObject = object
		return &fakeObjectWriter{}
	})
	if _, err := provider.Upload(context.Background(), "../../etc/passwd", []byte("x"), "text/plain"); err != nil {
		t.Fatalf("Upload() error = %v", err)
	}
	if gotObject != "etc/passwd" {
		t.Fatalf("object = %q, want path clamped under root", gotObject)
	}

	dir := t.TempDir()
	local := media.NewLocalStorageProvider(filepath.Join(dir, "uploads"), "/uploads")
	url, err := local.Upload(context.Background(), "../escape.txt", []byte("x"), "text/plain")
	if err != nil {
		t.Fatalf("local Upload() error = %v", err)
	}
	if url != "/uploads/escape.txt" {
		t.Fatalf("url = %q", url)
	}
	if _, err := os.Stat(filepath.Join(dir, "uploads", "escape.txt")); err != nil {
		t.Fatalf("file not written inside base dir: %v", err)
	}
}
