package main

import (
	"strings"
	"testing"
)

func TestReadReview(t *testing.T) {
	valid, err := readReview(strings.NewReader(`{"rating":5,"comment":"  <b>Bagus</b>  "}`))
	if err != nil || valid.Comment != "<b>Bagus</b>" || valid.Rating != 5 {
		t.Fatal("expected trimmed plain text and five stars")
	}
	for _, raw := range []string{
		`{"rating":0,"comment":"test"}`,
		`{"rating":6,"comment":"test"}`,
		`{"rating":1.5,"comment":"test"}`,
		`{"rating":4,"comment":"  "}`,
		`{"rating":4,"comment":"ok","user_id":2}`,
		`{"rating":4,"comment":"ok"} {}`,
		`{"rating":4,"comment":"` + strings.Repeat("a", 1001) + `"}`,
	} {
		if _, err := readReview(strings.NewReader(raw)); err == nil {
			t.Error("invalid review accepted", raw)
		}
	}
}
