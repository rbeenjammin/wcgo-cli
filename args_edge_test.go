package main

import "testing"

func TestParseArgsRejectsUnknownFlag(t *testing.T) {
	if _, err := parseArgs([]string{"notes.txt", "--bogus"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestParseArgsAcceptsTopEquals(t *testing.T) {
	got, err := parseArgs([]string{"--top=4", "notes.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if got.top != 4 || got.path != "notes.txt" {
		t.Fatalf("unexpected options: %#v", got)
	}
}
