package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestResolveAbsolute(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libz.so.1")
	if err := os.WriteFile(lib, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !resolve(lib, nil) {
		t.Fatalf("expected %s to resolve", lib)
	}
}

func TestResolveSearchDirs(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "libm.so.6"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !resolve("libm.so.6", []string{"/nonexistent", dir}) {
		t.Fatal("expected library to resolve in the second directory")
	}
	if resolve("libc.so.6", []string{dir}) {
		t.Fatal("unexpected resolution for an absent library")
	}
}

func TestMissingLibs(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "libz.so.1"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := missingLibs([]string{"libc.so.6", "libz.so.1"}, []string{dir})
	want := []string{"libc.so.6"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestFilterMissing(t *testing.T) {
	report := []Binary{
		{Path: "bin/a", Needed: []string{"libz.so.1"}},
		{Path: "bin/b", Needed: []string{"libz.so.1"}, Missing: []string{"libz.so.1"}},
	}
	got := filterMissing(report)
	if len(got) != 1 || got[0].Path != "bin/b" {
		t.Fatalf("unexpected filter result: %+v", got)
	}
}

func TestScanTreeSkipsNonELF(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("plain"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := scanTree(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("expected no binaries, got %+v", got)
	}
}

func TestAnnotate(t *testing.T) {
	report := []Binary{{Path: "bin/a", Missing: []string{"libssl.so.3", "libz.so.1"}}}
	annotate(report, Catalog{"libssl.so.3": "libssl3"})
	want := map[string]string{"libssl.so.3": "libssl3"}
	if !reflect.DeepEqual(report[0].Packages, want) {
		t.Fatalf("got %v want %v", report[0].Packages, want)
	}
}

func TestBuildReportMissingOnly(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := buildReport(options{missingOnly: true, roots: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	if len(report) != 0 {
		t.Fatalf("expected an empty report, got %+v", report)
	}
}

func TestRunRejectsEmptyArgs(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("got exit %d want 2", code)
	}
}
