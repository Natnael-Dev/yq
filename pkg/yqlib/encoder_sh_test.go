//go:build !yq_nosh

package yqlib

import (
	"bytes"
	"strings"
	"testing"
)

func TestShEncoderErrorMessageNamesSh(t *testing.T) {
	node := &CandidateNode{Kind: SequenceNode, Tag: "!!seq"}

	var output bytes.Buffer
	err := NewShEncoder().Encode(&output, node)
	if err == nil {
		t.Fatal("expected an error encoding a sequence node as sh, got nil")
	}

	msg := err.Error()
	if !strings.Contains(msg, "as sh") {
		t.Errorf("expected error to contain %q, got %q", "as sh", msg)
	}
	if strings.Contains(msg, "URI") {
		t.Errorf("expected error not to mention URI, got %q", msg)
	}
}
