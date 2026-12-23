// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ld

import (
	"bytes"
	"cmd/internal/buildid"
	"debug/pe"
	"fmt"
	"internal/testenv"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPEExternalContentIdentity(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("requires PE external linking")
	}
	testenv.MustHaveGoBuild(t)
	testenv.MustHaveCGO(t)
	dir := t.TempDir()
	source, exe := filepath.Join(dir, "main.go"), filepath.Join(dir, "main.exe")
	if err := os.WriteFile(source, []byte("package main\nimport \"C\"\nfunc main() {}\n"), 0666); err != nil {
		t.Fatal(err)
	}
	var want [32]byte
	for i, id := range []string{"action-one", "action-two"} {
		cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-o", exe, "-ldflags=-linkmode=external -buildid="+id, source)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build: %v\n%s", err, out)
		}
		data, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		// Normalize the ID wherever it occurs, including the recorded build flags.
		// A secondary linker-generated hash of the ID cannot be normalized this way.
		matches, hash, err := buildid.FindAndHash(bytes.NewReader(data), id, 0)
		if err != nil || len(matches) == 0 {
			t.Fatalf("FindAndHash: %v, matches %v", err, matches)
		}
		if i == 0 {
			want = hash
		} else if hash != want {
			t.Fatal("changing only the action ID changed the PE content identity")
		}
	}
}

func TestPEExternalDataBoundary(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("requires PE external linking")
	}
	testenv.MustHaveGoBuild(t)
	testenv.MustHaveCGO(t)
	dir := t.TempDir()
	source, exe := filepath.Join(dir, "main.go"), filepath.Join(dir, "main.exe")
	// Vary initialized pointer data across the external COFF section alignment.
	// The BSS and following SEH sections must retain their assigned addresses.
	for n := 1; n <= 4; n++ {
		text := fmt.Sprintf(`package main
import "C"
var x int
var data = [%d]*int{&x}
var bss *int
func main() {
 if bss != nil { panic("BSS was not zeroed") }
 bss = data[0]
 *bss = 42
 if x != 42 { panic("incorrect data relocation") }
}
`, n)
		if err := os.WriteFile(source, []byte(text), 0666); err != nil {
			t.Fatal(err)
		}
		cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-o", exe, "-ldflags=-linkmode=external", source)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("data length %d: %v\n%s", n, err, out)
		}
		if out, err := testenv.Command(t, exe).CombinedOutput(); err != nil {
			t.Fatalf("data length %d execution: %v\n%s", n, err, out)
		}
	}
}

// A Windows binary must not read the pre-Go 1.28 dynamic TLS slot after
// returning from an ABI0 call. Check the linked image even on cross hosts.
func TestWindowsAMD64GReload(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	exe := filepath.Join(t.TempDir(), "hello.exe")
	// Exercise both ordinary text and the separate FIPS text section.
	source := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(source, []byte("package main\nimport \"crypto/sha256\"\nfunc main() { println(sha256.Sum256(nil)[0]) }\n"), 0666); err != nil {
		t.Fatal(err)
	}
	cmd := testenv.Command(t, testenv.GoToolPath(t), "build", "-o", exe, source)
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building Windows executable: %v\n%s", err, out)
	}
	f, err := pe.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	text, err := f.Section(".text").Data()
	if err != nil {
		t.Fatal(err)
	}
	// MOVQ disp32(IP), R14; MOVQ GS:(R14), R14; MOVQ (R14), R14.
	for i := 0; i+14 <= len(text); i++ {
		if text[i] == 0x4c && string(text[i:i+3]) == "\x4c\x8b\x35" &&
			string(text[i+7:i+14]) == "\x65\x4d\x8b\x36\x4d\x8b\x36" {
			t.Fatalf("legacy Windows g reload at .text+%#x", i)
		}
	}
}
