package udm

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyFilePreservesSourceAndSupportsRetry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "1.dat")
	data := []byte("12345678volume data")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for i := 0; i < 2; i++ {
		key, size, err := (&BackendStorage{}).CopyFile(f, nil, 0)
		if err != nil || key != generateFileKey(path, data[:superBlockSize]) || size != int64(len(data)) {
			t.Fatalf("copy: key=%q size=%d err=%v", key, size, err)
		}
		source, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		cached, err := os.Stat(buildInternalCacheFilePath(path))
		if err != nil || !os.SameFile(source, cached) {
			t.Fatalf("cache is not a link to source: %v", err)
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(buildInternalCacheFilePath(path))
	if err != nil || string(got) != string(data) {
		t.Fatalf("cache after source removal: %q, %v", got, err)
	}
}

func TestCopyFileRejectsUnrelatedCache(t *testing.T) {
	path := filepath.Join(t.TempDir(), "1.dat")
	if err := os.WriteFile(path, []byte("12345678source"), 0600); err != nil {
		t.Fatal(err)
	}
	cache := buildInternalCacheFilePath(path)
	if err := os.MkdirAll(filepath.Dir(cache), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cache, []byte("12345678stale"), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, _, err := (&BackendStorage{}).CopyFile(f, nil, 0); err == nil {
		t.Fatal("expected error for unrelated cache")
	}
	got, err := os.ReadFile(cache)
	if err != nil || string(got) != "12345678stale" {
		t.Fatalf("cache changed: %q, %v", got, err)
	}
}

func TestCopyFileRejectsReplacedSourcePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "1.dat")
	if err := os.WriteFile(path, []byte("12345678original"), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("12345678replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := (&BackendStorage{}).CopyFile(f, nil, 0); err == nil {
		t.Fatal("expected error for replaced source path")
	}
}
