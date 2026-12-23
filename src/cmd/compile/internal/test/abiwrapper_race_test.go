// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package test

import (
	"cmd/internal/archive"
	"cmd/internal/goobj"
	"cmd/internal/objabi"
	"internal/buildcfg"
	"internal/platform"
	"internal/testenv"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestABIWrapperNoRaceInstrumentation verifies that compiler-generated
// ABI0->ABIInternal wrappers are not instrumented under -race.
func TestABIWrapperNoRaceInstrumentation(t *testing.T) {
	if !platform.RaceDetectorSupported(runtime.GOOS, runtime.GOARCH) {
		t.Skipf("race detector not supported on %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	if !buildcfg.Experiment.RegabiWrappers {
		t.Skipf("ABI wrappers not enabled on %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	testenv.MustHaveGoBuild(t)

	dir := t.TempDir()
	src := filepath.Join(dir, "x.go")
	const code = `package main

import _ "unsafe"

var sink int

//go:linkname F
func F(x int) int {
	sink = x
	return x + 1
}
`
	if err := os.WriteFile(src, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-race", "-p=main", "-o", filepath.Join(dir, "x.o"), src)
	outBytes, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("compile failed: %v\n%s", err, outBytes)
	}

	// LLVM does not emit the native -S listing. Inspect call relocations
	// in the actual object, including both definitions of main.F.
	f, err := os.Open(filepath.Join(dir, "x.o"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	a, err := archive.Parse(f, false)
	if err != nil {
		t.Fatal(err)
	}
	var sawWrapper, sawInternal bool
	for _, e := range a.Entries {
		if e.Type != archive.EntryGoObj {
			continue
		}
		data := make([]byte, e.Obj.Size)
		if _, err := f.ReadAt(data, e.Obj.Offset); err != nil {
			t.Fatal(err)
		}
		r := goobj.NewReaderFromBytes(data, false)
		for i := uint32(0); i < uint32(r.NSym()+r.NHashed64def()+r.NHasheddef()+r.NNonpkgdef()); i++ {
			s := r.Sym(i)
			if s.Name(r) != "main.F" || objabi.SymKind(s.Type()) != objabi.STEXT {
				continue
			}
			var hasRace bool
			for _, rel := range r.Relocs(i) {
				switch resolveObjectSym(r, rel.Sym()) {
				case "runtime.racefuncenter", "runtime.racefuncexit":
					hasRace = true
				}
			}
			switch s.ABI() {
			case 0:
				sawWrapper = true
				if hasRace {
					t.Error("main.F ABI wrapper unexpectedly instrumented")
				}
			case 1:
				sawInternal = true
				if !hasRace {
					t.Error("main.F (ABIInternal) not instrumented")
				}
			}
		}
	}
	if !sawWrapper || !sawInternal {
		t.Fatalf("main.F definitions: ABI0=%v ABIInternal=%v", sawWrapper, sawInternal)
	}
}
