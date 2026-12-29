package storage

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestGetFileURL_SignsForPublicEndpoint(t *testing.T) {
	base := S3Config{Region: "garage", Endpoint: "http://garage:3902", AccessKeyID: "k", SecretAccessKey: "s", ForcePathStyle: true}

	internal, err := NewS3Storage(base, nil)
	if err != nil {
		t.Fatal(err)
	}
	u, err := internal.GetFileURL(context.Background(), "maagi-storage/a/b.png", time.Minute)
	if err != nil || !strings.HasPrefix(u, "http://garage:3902/") {
		t.Fatalf("without a public endpoint, url = %q err = %v", u, err)
	}

	base.PublicEndpoint = "https://files.example.com"
	public, err := NewS3Storage(base, nil)
	if err != nil {
		t.Fatal(err)
	}
	u, err = public.GetFileURL(context.Background(), "maagi-storage/a/b.png", time.Minute)
	if err != nil || !strings.HasPrefix(u, "https://files.example.com/") {
		t.Fatalf("with a public endpoint, url = %q err = %v", u, err)
	}
}
