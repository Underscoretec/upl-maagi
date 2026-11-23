package storage

import (
	"context"
	"testing"
)

// Regression: prior to the 2026-05-16 fix, calling any method on an adapter
// constructed with a nil inner StorageService panicked with a SIGSEGV. The
// ResultCleanupService observed this in production when the Files module's
// storage backend hadn't yet initialized when the cleanup goroutine ran.
//
// All four methods must now return a clear error instead of panicking, so
// callers can degrade gracefully.

func TestFileStorageAdapter_Delete_NilStorage_ReturnsError(t *testing.T) {
	a := NewFileStorageAdapter(nil, "bucket")

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Delete with nil storage should not panic, but got: %v", r)
		}
	}()

	err := a.Delete(context.Background(), "any-file")
	if err == nil {
		t.Fatal("expected error when storage is nil, got nil")
	}
}

func TestFileStorageAdapter_Upload_NilStorage_ReturnsError(t *testing.T) {
	a := NewFileStorageAdapter(nil, "bucket")

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Upload with nil storage should not panic, but got: %v", r)
		}
	}()

	_, err := a.Upload(context.Background(), "f", []byte("content"))
	if err == nil {
		t.Fatal("expected error when storage is nil, got nil")
	}
}

func TestFileStorageAdapter_Download_NilStorage_ReturnsError(t *testing.T) {
	a := NewFileStorageAdapter(nil, "bucket")

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Download with nil storage should not panic, but got: %v", r)
		}
	}()

	_, err := a.Download(context.Background(), "f")
	if err == nil {
		t.Fatal("expected error when storage is nil, got nil")
	}
}

func TestFileStorageAdapter_GeneratePresignedURL_NilStorage_ReturnsError(t *testing.T) {
	a := NewFileStorageAdapter(nil, "bucket")

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("GeneratePresignedURL with nil storage should not panic, but got: %v", r)
		}
	}()

	_, err := a.GeneratePresignedURL(context.Background(), "f", 3600)
	if err == nil {
		t.Fatal("expected error when storage is nil, got nil")
	}
}
