package media

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"

	"cloud.google.com/go/storage"
)

type StorageProvider interface {
	Upload(ctx context.Context, relativePath string, data []byte, contentType string) (string, error)
}

// LocalStorageProvider writes files to local disk
type LocalStorageProvider struct {
	BaseDir string
	BaseURL string
}

var _ StorageProvider = (*LocalStorageProvider)(nil)

func NewLocalStorageProvider(baseDir, baseURL string) *LocalStorageProvider {
	if baseDir == "" {
		baseDir = "./uploads"
	}
	if baseURL == "" {
		baseURL = "/uploads"
	}
	return &LocalStorageProvider{
		BaseDir: baseDir,
		BaseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (l *LocalStorageProvider) Upload(_ context.Context, relativePath string, data []byte, _ string) (string, error) {
	objectPath, err := cleanObjectPath(relativePath)
	if err != nil {
		return "", err
	}
	targetPath := filepath.Join(l.BaseDir, filepath.FromSlash(objectPath))

	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return "", fmt.Errorf("create storage directories: %w", err)
	}

	if err := os.WriteFile(targetPath, data, 0644); err != nil {
		return "", fmt.Errorf("write uploaded file: %w", err)
	}

	return l.BaseURL + "/" + objectPath, nil
}

type ObjectWriterFactory func(ctx context.Context, bucket, object, contentType string) io.WriteCloser

type GCSStorageProvider struct {
	BucketName string
	newWriter  ObjectWriterFactory
}

var _ StorageProvider = (*GCSStorageProvider)(nil)

func NewGCSStorageProvider(client *storage.Client, bucketName string) *GCSStorageProvider {
	return NewGCSStorageProviderWithWriter(bucketName, func(ctx context.Context, bucket, object, contentType string) io.WriteCloser {
		writer := client.Bucket(bucket).Object(object).NewWriter(ctx)
		writer.ContentType = contentType
		writer.CacheControl = "public, max-age=31536000, immutable"
		return writer
	})
}

func NewGCSStorageProviderWithWriter(bucketName string, newWriter ObjectWriterFactory) *GCSStorageProvider {
	return &GCSStorageProvider{
		BucketName: bucketName,
		newWriter:  newWriter,
	}
}

func (g *GCSStorageProvider) Upload(ctx context.Context, relativePath string, data []byte, contentType string) (string, error) {
	if g.BucketName == "" {
		return "", fmt.Errorf("cloud storage bucket is not configured")
	}
	objectPath, err := cleanObjectPath(relativePath)
	if err != nil {
		return "", err
	}

	writer := g.newWriter(ctx, g.BucketName, objectPath, contentType)
	if _, err := writer.Write(data); err != nil {
		_ = writer.Close()
		return "", fmt.Errorf("write object to cloud storage: %w", err)
	}

	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("finalize cloud storage upload: %w", err)
	}

	return fmt.Sprintf("https://storage.googleapis.com/%s/%s", g.BucketName, objectPath), nil
}

func cleanObjectPath(relativePath string) (string, error) {
	cleaned := path.Clean("/" + strings.ReplaceAll(relativePath, "\\", "/"))
	cleaned = strings.TrimPrefix(cleaned, "/")
	if cleaned == "" {
		return "", fmt.Errorf("storage path is empty")
	}
	return cleaned, nil
}
