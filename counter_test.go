package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTokenize(t *testing.T) {
	got := Tokenize("Don't stop, don't! 42 times.")
	want := []string{"don't", "stop", "don't", "42", "times"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Tokenize() = %#v, want %#v", got, want)
	}
}

func TestCountWords(t *testing.T) {
	counts := CountWords("Log log LOG file")
	want := map[string]int{"log": 3, "file": 1}
	if !reflect.DeepEqual(counts, want) {
		t.Fatalf("CountWords() = %#v, want %#v", counts, want)
	}
}

func TestTopWordsOrderingAndLimit(t *testing.T) {
	counts := map[string]int{"b": 2, "a": 2, "c": 3, "d": 1}
	got := TopWords(counts, 3)
	want := []WordCount{{"c", 3}, {"a", 2}, {"b", 2}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("TopWords() = %#v, want %#v", got, want)
	}
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr bool
	}{
		{"file and top", []string{"notes.txt", "--top", "3"}, options{path: "notes.txt", top: 3}, false},
		{"top before file", []string{"--top=2", "notes.txt"}, options{path: "notes.txt", top: 2}, false},
		{"default top", []string{"notes.txt"}, options{path: "notes.txt", top: 10}, false},
		{"missing file", []string{"--top", "2"}, options{}, true},
		{"bad top", []string{"notes.txt", "--top", "0"}, options{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs() error = %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseArgs() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestRunPrintsTopWords(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("audit log audit config log audit"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := run([]string{path, "--top", "2"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("run() code = %d, stderr = %q", code, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
	if !strings.Contains(stdout.String(), "3  audit") || !strings.Contains(stdout.String(), "2  log") {
		t.Fatalf("unexpected output: %q", stdout.String())
	}
}

func TestRunMissingFile(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"missing.txt"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("run() code = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "wcgo:") {
		t.Fatalf("unexpected stderr: %q", stderr.String())
	}
}
