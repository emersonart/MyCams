package api

import (
	"testing"

	"github.com/mycams/mycams/internal/db"
)

func TestApplyPTZInversion(t *testing.T) {
	capsNone := db.Capabilities{}
	if got := applyPTZInversion("left", capsNone); got != "left" {
		t.Fatalf("expected left unchanged, got %q", got)
	}

	capsH := db.Capabilities{InvertPTZHorizontal: true}
	if got := applyPTZInversion("left", capsH); got != "right" {
		t.Fatalf("expected left -> right, got %q", got)
	}
	if got := applyPTZInversion("right", capsH); got != "left" {
		t.Fatalf("expected right -> left, got %q", got)
	}
	if got := applyPTZInversion("up", capsH); got != "up" {
		t.Fatalf("expected up unchanged with only H inversion, got %q", got)
	}

	capsV := db.Capabilities{InvertPTZVertical: true}
	if got := applyPTZInversion("up", capsV); got != "down" {
		t.Fatalf("expected up -> down, got %q", got)
	}
	if got := applyPTZInversion("down", capsV); got != "up" {
		t.Fatalf("expected down -> up, got %q", got)
	}

	capsBoth := db.Capabilities{InvertPTZHorizontal: true, InvertPTZVertical: true}
	if got := applyPTZInversion("zoom_in", capsBoth); got != "zoom_in" {
		t.Fatalf("expected zoom_in unchanged, got %q", got)
	}
	if got := applyPTZInversion("stop", capsBoth); got != "stop" {
		t.Fatalf("expected stop unchanged, got %q", got)
	}
}
