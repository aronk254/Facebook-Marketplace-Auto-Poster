package utils

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestReturnItemDetailsDoesNotPanicOnShortLines(t *testing.T) {
	dir := t.TempDir()
	// "category" / "condition" without colon used to panic (slice out of range).
	txt := "title: x\ncategory\ncondition\nprice: 1\n"
	if err := os.WriteFile(filepath.Join(dir, "details.txt"), []byte(txt), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReturnItemDetails(dir, nil, rand.New(rand.NewSource(1)), nil); err != nil {
		t.Fatal(err)
	}
}

func TestReturnEntryImagesOnlyImages(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.jpg", "b.PNG", ".DS_Store", "details.txt", "notes.json"} {
		os.WriteFile(filepath.Join(dir, n), nil, 0o644)
	}
	got, err := ReturnEntryImages(dir, rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 images, got %v", got)
	}
}
