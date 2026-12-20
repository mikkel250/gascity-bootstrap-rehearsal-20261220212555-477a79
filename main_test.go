package main

import "testing"

func TestRender(t *testing.T) {
	if got := render([]string{"AA-123"}); got != "AA-123\n" {
		t.Fatalf("render() = %q", got)
	}
}
