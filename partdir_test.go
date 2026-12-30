package main

import "testing"

func TestGetPartDirKeepsMultiDotBasename(t *testing.T) {
	d := NewDownloader(4, false)
	got := d.getPartDir("go1.17.7.src.tar.gz")
	want := "go1.17.7.src.tar.gz.parts"
	if got != want {
		t.Fatalf("getPartDir() = %q, want %q", got, want)
	}
	if got == "go1" || got == "." {
		t.Fatalf("bad part dir %q", got)
	}
}

func TestGetPartDirSimpleName(t *testing.T) {
	d := NewDownloader(4, false)
	got := d.getPartDir("file.bin")
	if got != "file.bin.parts" {
		t.Fatalf("got %q", got)
	}
}
