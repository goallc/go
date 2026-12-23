// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !compiler_bootstrap

package ssacompile

import (
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/ssa/block"
	"cmd/compile/internal/ssa/ssaop"
	"cmd/compile/internal/types"
	"cmd/internal/obj"
	"cmd/internal/src"
	"testing"
)

func TestLLVMX86CPUFeatureGuard(t *testing.T) {
	pkg := types.NewPkg("internal/cpu", "cpu")
	x86Type := types.NewStruct([]*types.Field{
		types.NewField(src.NoXPos, pkg.Lookup("HasAVX2"), types.Types[types.TBOOL]),
	})
	types.CalcStructSize(x86Type)
	sb := &ssa.Value{Op: ssaop.OpSB}
	addr := &ssa.Value{Op: ssaop.OpAddr, Type: types.NewPtr(x86Type), Aux: &obj.LSym{Name: "internal/cpu.X86"}, Args: []*ssa.Value{sb}}
	offPtr := &ssa.Value{Op: ssaop.OpOffPtr, AuxInt: x86Type.Field(0).Offset, Args: []*ssa.Value{addr}}
	load := &ssa.Value{Op: ssaop.OpLoad, Args: []*ssa.Value{offPtr}}
	enabled := &ssa.Block{ID: 2}
	disabled := &ssa.Block{ID: 3}

	guard := &ssa.Block{
		Func:     &ssa.Func{Pass: &ssa.Pass{}},
		Kind:     block.BlockIf,
		Controls: [2]*ssa.Value{load, nil},
		Succs:    []ssa.Edge{{B: enabled}, {B: disabled}},
	}

	if caps, taken := ifEffect(guard); caps != ssa.CPUavx|ssa.CPUavx2 || taken != 0 {
		t.Fatalf("native positive guard = (%v, %d)", caps, taken)
	}

	not := &ssa.Value{Op: ssaop.OpNot, Args: []*ssa.Value{load}}
	guard.Controls[0] = not

	if caps, taken := ifEffect(guard); caps != ssa.CPUavx|ssa.CPUavx2 || taken != 1 {
		t.Fatalf("native negated guard = (%v, %d)", caps, taken)
	}
	// Shared recognition must not merge the two analyses' feature policies.
	x86Type.Field(0).Sym = pkg.Lookup("HasFMA")
	if caps, _ := ifEffect(guard); caps != ssa.CPUNone {
		t.Fatalf("shared recognition widened native FMA policy: %v", caps)
	}

}
