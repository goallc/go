// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"os"
	"testing"
)

func TestGeneratedLowerings(t *testing.T) {
	const path = "../../../../../cmd/compile/internal/ssa/simd_table.go"
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(generate(), want) {
		t.Fatalf("stale GoALLC SIMD table, regenerate with go run . > %s", path)
	}
}
