// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"bytes"
	"fmt"
	"internal/platform"
	"internal/testenv"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestLLVMDeterministicOutput(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "p.go")
	// All four source names refer to the same SSA argument. Iterating
	// NamedValues as a map used to give that argument a random LLVM name.
	var code strings.Builder
	code.WriteString(`package p
func F(p *int, n int) int { q := p; r := q; s := r; if n > 0 { return *s }; return *q }
// Exercise independent ABI0 result homes like internal/cpu.cpuid.
func readWords(x uint32) (uint32, uint32, uint32, uint32)
func Words(dst *[8]uint32) {
    dst[0], dst[1], dst[2], dst[3] = readWords(1)
    dst[4], dst[5], dst[6], dst[7] = readWords(2)
}
type Node struct { Next *Node; Value int }
func (n Node) Get() int { return n.Value }
var Method = (*Node).Get
var Nodes = map[int]*Node{1: {Value: 42}, 2: {Value: 13}}
var Interface interface{ Get() int } = Node{Value: 7}
//go:noinline
func Closures(n *Node) (func(int) func() int, func() int) {
    return func(x int) func() int {
        return func() int { n.Value += x; return n.Value }
    }, func() int { return n.Value }
}
//go:noinline
func Deferred(n *Node) (result int) {
    defer func() { result += n.Value }()
    return Interface.Get()
}
func Generic[T comparable](x T) func(T) bool {
    return func(y T) bool { return x == y }
}
var Compare = Generic(Node{})
//go:noinline
func Observe(p *int) { *p += 1 }
func ScopedLocals(x int) int {
    { v := x; Observe(&v); x += v }; { v := x+1; Observe(&v); x += v }
    return x
}
`)
	// ScopedLocals deliberately declares same-named variables on one line:
	// their distinct lexical scopes must survive debug-variable deduplication.
	// Several roots and nested closures exercise both worker scheduling and
	// the parent-before-closure dependency. Retain calls and pointer data so
	// LLVM declarations, GC metadata, and debug metadata participate too.
	for i := 0; i < 16; i++ {
		fmt.Fprintf(&code, "//go:noinline\nfunc Work%d(n *Node, x int) int { f, g := Closures(n); for j := 0; j < x; j++ { x ^= j * %d }; return f(x)() + g() + Deferred(n) + Method(n) }\n", i, i+1)
	}
	if err := os.WriteFile(source, []byte(code.String()), 0600); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(dir, "p.a")
	want := make(map[string][]byte)
	for i := 0; i < 16; i++ {
		workers := 1 << (i % 4)
		cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-enablellvm", fmt.Sprintf("-c=%d", workers), "-p=p", "-llvm-keep-ir", "-o", archive, source)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("compile %d: %v\n%s", i, err, out)
		}
		for _, suffix := range []string{"", ".ll", ".opt.ll"} {
			got, err := os.ReadFile(archive + suffix)
			if err != nil {
				t.Fatal(err)
			}
			if i == 0 {
				want[suffix] = got
			} else if !bytes.Equal(got, want[suffix]) {
				t.Fatalf("compile %d produced different output for %s", i, filepath.Base(archive+suffix))
			}
		}
	}
}

// TestLLVMOptimizationFlags checks the emitted IR, so both frontend and LLVM
// optimizations must honor the requested mode.
func TestLLVMOptimizationFlags(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "p.go")
	code := `package p
func Callee(x int) int { return x + 1 }
func Caller(x int) int { return Callee(x) }
//go:noinline
func Identity(x int) int { y := x + 1; return y - 1 }
`
	if err := os.WriteFile(source, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name                     string
		flags                    []string
		wantCall, wantArithmetic bool
	}{
		{"default", nil, false, false},
		{"noinline", []string{"-l"}, true, false},
		{"noopt", []string{"-N"}, false, true},
		{"debug", []string{"-N", "-l"}, true, true},
		{"inline-again", []string{"-l=2"}, false, false},
		{"explicit-o2", []string{"-N", "-l", "-llvm-opt-passes=default<O2>"}, true, false},
		{"explicit-none", []string{"-N", "-l", "-llvm-opt-passes=none"}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			archive := filepath.Join(dir, tc.name+".a")
			args := []string{"tool", "compile", "-enablellvm", "-p=p", "-llvm-keep-ir", "-o", archive}
			args = append(args, tc.flags...)
			args = append(args, source)
			if out, err := testenv.Command(t, testenv.GoToolPath(t), args...).CombinedOutput(); err != nil {
				t.Fatalf("compile: %v\n%s", err, out)
			}
			data, err := os.ReadFile(archive + ".opt.ll")
			if err != nil {
				t.Fatal(err)
			}
			body := func(name string) string {
				re := regexp.MustCompile(`(?ms)^define [^\n]*@p\.` + name + `\([^\n]*\n(.*?)^}`)
				m := re.FindSubmatch(data)
				if m == nil {
					t.Fatalf("missing IR for %s", name)
				}
				return string(m[1])
			}
			caller := body("Caller")
			if got := strings.Contains(caller, "@p.Callee("); got != tc.wantCall {
				t.Errorf("Callee call = %v, want %v:\n%s", got, tc.wantCall, caller)
			}
			identity := body("Identity")
			if got := strings.Contains(identity, "add i64") || strings.Contains(identity, "sub i64"); got != tc.wantArithmetic {
				t.Errorf("Identity arithmetic = %v, want %v:\n%s", got, tc.wantArithmetic, identity)
			}
		})
	}
}

// Heap results must describe the source variable through its canonical heap
// pointer home, rather than only describing the compiler's &result temporary.
func TestLLVMHeapDebugLocation(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "p.go")
	code := `package p
var Escaped *int
//go:noinline
func HeapResult() (result int) {
	Escaped = &result
	result = 42
	return
}
`
	if err := os.WriteFile(source, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(dir, "p.a")
	cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-enablellvm", "-N", "-l", "-llvm-keep-ir", "-p=p", "-o", archive, source)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile: %v\n%s", err, out)
	}
	ir, err := os.ReadFile(archive + ".ll")
	if err != nil {
		t.Fatal(err)
	}
	id := regexp.MustCompile(`(?m)^(![0-9]+) = !DILocalVariable\(name: "result",`).FindSubmatch(ir)
	if id == nil {
		t.Fatal("missing result variable metadata")
	}
	declare := regexp.MustCompile(`#dbg_declare\(ptr %[^,]+, ` + string(id[1]) + `, !DIExpression\(DW_OP_deref\),`)
	if !declare.Match(ir) {
		t.Fatalf("heap result has no indirect location:\n%s", ir)
	}
}

// Source SSA descriptions must survive ABI copy elision without asking the
// backend to reconstruct variables from temporary stack addresses.
func TestLLVMSSADebugValues(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "p.go")
	code := `package p
//go:noinline
func Callee(x int) int { return x + 1 }
//go:noinline
func Scalar(x int) int {
	value := x + 7
	callResult := Callee(value)
	return callResult + value
}
type Pair struct { A, B int }
//go:noinline
func Pieces(x int) int {
	pair := Pair{x+3, x*5}
	return Callee(pair.A) + pair.B
}
//go:noinline
func Source(x int) (int, int, int, int, int, int, int, int, int, int) {
	return x, x, x, x, x, x, x, x, x, x+1
}
//go:noinline
func MemoryResult(x int) int {
	_, _, _, _, _, _, _, _, _, memoryResult := Source(x)
	return Callee(memoryResult)
}
`
	if err := os.WriteFile(source, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(dir, "p.a")
	cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-enablellvm", "-l", "-llvm-keep-ir", "-p=p", "-o", archive, source)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compile: %v\n%s", err, out)
	}
	for _, suffix := range []string{".ll", ".opt.ll"} {
		data, err := os.ReadFile(archive + suffix)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct{ name, expression string }{
			{"value", ""}, {"callResult", ""}, {"memoryResult", ""},
			{"pair", "DW_OP_LLVM_fragment, 0, 64"},
			{"pair", "DW_OP_LLVM_fragment, 64, 64"},
		} {
			id := regexp.MustCompile(`(?m)^(![0-9]+) = !DILocalVariable\(name: "` + tc.name + `",`).FindSubmatch(data)
			if id == nil {
				t.Fatalf("%s: missing %s metadata", suffix, tc.name)
			}
			value := regexp.MustCompile(`#dbg_value\(i64 %[^,]+, ` + string(id[1]) + `, !DIExpression\(` + tc.expression + `\),`)
			if !value.Match(data) {
				t.Errorf("%s: missing SSA description for %s (%s)\n%s", suffix, tc.name, tc.expression, data)
			}
		}
	}
}

// Lifecycle markers and race exit instrumentation can separate aggregate
// result reads from their ABI stores. Neither path may create enormous LLVM
// first-class values, including when optimization is disabled.
func TestLLVMMemorySnapshot(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	source := filepath.Join(runtime.GOROOT(), "test", "llvm_memory_snapshot.go")
	for _, mode := range []string{"plain", "race"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "race" {
				testenv.MustHaveCGO(t)
				if !platform.RaceDetectorSupported(runtime.GOOS, runtime.GOARCH) {
					t.Skip("race detector not supported")
				}
			}
			for _, flags := range []string{"-enablellvm", "-enablellvm -N -l"} {
				t.Run(flags, func(t *testing.T) {
					exe := filepath.Join(t.TempDir(), "snapshot.exe")
					args := []string{"build", "-gcflags=" + flags, "-o", exe}
					if mode == "race" {
						args = append(args, "-race")
					}
					args = append(args, source)
					cmd := testenv.Command(t, testenv.GoToolPath(t), args...)
					if out, err := cmd.CombinedOutput(); err != nil {
						t.Fatalf("build: %v\n%s", err, out)
					}
					if out, err := testenv.Command(t, exe).CombinedOutput(); err != nil {
						t.Fatalf("run: %v\n%s", err, out)
					}
				})
			}
		})
	}
}

func TestLLVMDwarfFlag(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "p.go")
	code := `package p
var Global int
func Add(x int) int { return x + Global }
func Caller(x int) int { return Add(x) }
`
	if err := os.WriteFile(source, []byte(code), 0600); err != nil {
		t.Fatal(err)
	}
	for _, dwarf := range []bool{true, false} {
		t.Run(fmt.Sprint(dwarf), func(t *testing.T) {
			archive := filepath.Join(dir, fmt.Sprintf("p-%t.a", dwarf))
			cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-enablellvm", fmt.Sprintf("-dwarf=%t", dwarf), "-llvm-keep-ir", "-p=p", "-o", archive, source)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("compile: %v\n%s", err, out)
			}
			for _, suffix := range []string{".ll", ".opt.ll"} {
				data, err := os.ReadFile(archive + suffix)
				if err != nil {
					t.Fatal(err)
				}
				ir := string(data)
				for _, marker := range []string{"!DILocalVariable(", "#dbg_value("} {
					if got := strings.Contains(ir, marker); got != dwarf {
						t.Errorf("%s: %s present = %v, want %v", suffix, marker, got, dwarf)
					}
				}
				if suffix == ".ll" {
					checkLLVMAbstractFunctionMappings(t, ir)
				}
				// Disabling DWARF must retain the locations and inline stacks
				// that the GoObj writer uses for runtime traceback metadata.
				for _, marker := range []string{`!DIModule(`, `!"Dwarf Version"`, "!DIGlobalVariable(", "!DIBasicType(", "!DISubprogram(", "!DILocation(", "inlinedAt:"} {
					if !strings.Contains(ir, marker) {
						t.Errorf("%s: missing %s", suffix, marker)
					}
				}
			}
		})
	}
}

// Each defined function already supplies its exact subprogram through !dbg.
// An inline instance sharing its symbol can still require a distinct mapping.
func checkLLVMAbstractFunctionMappings(t *testing.T, ir string) {
	t.Helper()
	for _, def := range regexp.MustCompile(`(?m)^define [^\n]+\n\s*goobj\.abstract:`).FindAllString(ir, -1) {
		if !strings.Contains(def, "!goobj.content_addressable") {
			t.Errorf("abstract closure lacks content identity: %s", def)
		}
	}
	definitions := regexp.MustCompile(`(?m)^define [^\n]* !dbg (![0-9]+)`).FindAllStringSubmatch(ir, -1)
	if len(definitions) == 0 {
		t.Fatal("missing function debug attachments")
	}
	for _, def := range definitions {
		mapping := regexp.MustCompile(`(?m)^![0-9]+ = !\{` + def[1] + `, ptr @`)
		if mapping.MatchString(ir) {
			t.Errorf("redundant function mapping for %s", def[1])
		}
	}
}

// A module without inline instances needs no custom debug-function table.
// Its functions must nevertheless remain roots after optimization, even when
// debug and runtime inline records are their only remaining users.
func TestLLVMDebugFunctionMappings(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	source := filepath.Join(t.TempDir(), "p.go")
	if err := os.WriteFile(source, []byte(`package p
func Add(x int) int { return x + 1 }
func Caller(x int) int { return Add(x) }
`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "p.a")
			cmd := testenv.Command(t, testenv.GoToolPath(t), "tool", "compile", "-enablellvm", "-l", "-llvm-keep-ir", "-p=p", "-o", output, source)
			cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH="+arch)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("compile: %v\n%s", err, out)
			}
			for _, suffix := range []string{".ll", ".opt.ll"} {
				data, err := os.ReadFile(output + suffix)
				if err != nil {
					t.Fatal(err)
				}
				ir := string(data)
				if strings.Contains(ir, "!goobj.debug.funcs") {
					t.Errorf("%s: unexpected debug-function table", suffix)
				}
				checkLLVMAbstractFunctionMappings(t, ir)
				roots := regexp.MustCompile(`(?m)^@llvm.compiler.used = .*`).FindString(ir)
				for _, name := range []string{"p.Add", "p.Caller"} {
					if !strings.Contains(roots, "ptr @"+name) {
						t.Errorf("%s: missing debug root %s", suffix, name)
					}
				}
			}
		})
	}
}

// An imported inline callee has no definition in the caller's module. Its
// subprogram must retain an explicit mapping to the external Go symbol.
func TestLLVMImportedInlineMappings(t *testing.T) {
	testenv.MustHaveGoBuild(t)
	dir := t.TempDir()
	depSource := filepath.Join(dir, "dep.go")
	if err := os.WriteFile(depSource, []byte("package dep\nfunc Add(x int) int { return x + 1 }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "p.go")
	if err := os.WriteFile(source, []byte("package p\nimport \"dep\"\nfunc Caller(x int) int { return dep.Add(x) }\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			dir := t.TempDir()
			depArchive := filepath.Join(dir, "dep.a")
			cfg := filepath.Join(dir, "importcfg")
			if err := os.WriteFile(cfg, []byte("packagefile dep="+depArchive+"\n"), 0600); err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(dir, "p.a")
			for _, args := range [][]string{
				{"-p=dep", "-o", depArchive, depSource},
				{"-p=p", "-importcfg", cfg, "-o", output, source},
			} {
				cmd := testenv.Command(t, testenv.GoToolPath(t), append([]string{"tool", "compile", "-enablellvm", "-llvm-keep-ir"}, args...)...)
				cmd.Env = append(cmd.Environ(), "GOOS=linux", "GOARCH="+arch)
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("compile: %v\n%s", err, out)
				}
			}
			for _, suffix := range []string{".ll", ".opt.ll"} {
				data, err := os.ReadFile(output + suffix)
				if err != nil {
					t.Fatal(err)
				}
				ir := string(data)
				checkLLVMAbstractFunctionMappings(t, ir)
				if !strings.Contains(ir, "!goobj.debug.funcs =") ||
					!regexp.MustCompile(`(?m)^![0-9]+ = !\{![0-9]+, ptr @dep.Add\}`).MatchString(ir) {
					t.Errorf("%s: missing imported inline mapping", suffix)
				}
				if !strings.Contains(ir, "inlinedAt:") {
					t.Errorf("%s: missing inline location", suffix)
				}
			}
		})
	}
}
