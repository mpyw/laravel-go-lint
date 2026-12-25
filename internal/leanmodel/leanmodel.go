// Package leanmodel runs the Lean model of the analyzers, proof/Main.lean,
// for the differential tests that hold the Go code to it.
//
// The tests that use it build with the leanmodel tag, and need
// LGL_LEAN_MODEL set to the built lglmodel binary. Under the tag a missing
// binary fails the test: a differential test that skips proves nothing.
package leanmodel

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"testing"

	"pgregory.net/rapid"
)

// A Model is a running Lean model. It answers one request at a time.
type Model struct {
	in  *json.Encoder
	out *bufio.Reader
}

// Start starts the Lean model, which ends with the test.
func Start(t *testing.T) *Model {
	t.Helper()
	bin := os.Getenv("LGL_LEAN_MODEL")
	if bin == "" {
		t.Fatal("LGL_LEAN_MODEL is not set: build it with `lake build` in proof/ and set it to proof/.lake/build/bin/lglmodel")
	}
	cmd := exec.Command(bin)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	m := &Model{json.NewEncoder(in), bufio.NewReader(out)}
	t.Cleanup(func() {
		// The model ends when it has read its last request.
		if err := in.Close(); err != nil {
			t.Error(err)
		}
		if rest, err := io.ReadAll(m.out); err != nil || len(rest) > 0 {
			t.Errorf("the Lean model gave more than its answers: %q, %v", rest, err)
		}
		if err := cmd.Wait(); err != nil {
			t.Errorf("the Lean model failed: %v", err)
		}
	})

	return m
}

// Ask sends a request to the Lean model, and reads its answer into answer. A
// request is a JSON object with "fn" naming the model's function.
//
//declscope:ignore overexported // the differential tests, behind leanmodel and the oracles' tags
func (m *Model) Ask(t rapid.TB, request map[string]any, answer any) {
	t.Helper()
	if err := m.in.Encode(request); err != nil {
		t.Fatalf("the Lean model takes no request: %v", err)
	}
	line, err := m.out.ReadBytes('\n')
	if err != nil {
		t.Fatalf("the Lean model gave no answer: %v", err)
	}
	var failed struct {
		Error *string `json:"error"`
	}
	if json.Unmarshal(line, &failed) == nil && failed.Error != nil {
		t.Fatalf("the Lean model refused a request: %s", *failed.Error)
	}
	if err := json.Unmarshal(line, answer); err != nil {
		t.Fatalf("the Lean model gave %s: %v", line, err)
	}
}
