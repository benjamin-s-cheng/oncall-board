package main

import (
	"strings"
	"testing"
)

func TestSaturdayKiln(t *testing.T) {
	pages, err := LoadDir("data")
	if err != nil {
		t.Fatal(err)
	}
	got := Ask("who is on kiln this Saturday", pages)
	if got.Refused || !strings.Contains(got.Reply, "Maya") {
		t.Fatalf("expected Maya, got %#v", got)
	}
}

func TestLeagueRefuses(t *testing.T) {
	pages, err := LoadDir("data")
	if err != nil {
		t.Fatal(err)
	}
	got := Ask("who won the league", pages)
	if !got.Refused {
		t.Fatalf("expected a refusal, got %#v", got)
	}
}
