// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !compiler_bootstrap

package ssa

import (
	"cmd/compile/internal/ssa/ssaop"
	"cmd/compile/internal/types"
	"fmt"
	"strings"
	"testing"

	"github.com/goallc/go-llvm"
)

// Masked loads have generic SSA operations but no current public intrinsic.
// Exercise their emitter directly, paired with stores; public stores also have
// the protected-page runtime regression in llvm_simd_masked_memory.
func TestLLVMSIMDMaskedMemory(t *testing.T) {
	oldTypes, oldModule := type2lTypes, CurrentModule
	type2lTypes = make(map[*types.Type]llvm.Type)
	defer func() { type2lTypes, CurrentModule = oldTypes, oldModule }()
	for i, bits := range []int{8, 16, 32, 64} {
		for _, width := range []int{128, 256, 512} {
			t.Run(fmt.Sprintf("%dx%d", bits, width/bits), func(t *testing.T) {
				typ := map[int]*types.Type{128: types.TypeVec128, 256: types.TypeVec256, 512: types.TypeVec512}[width]
				module := GlobalCtxt.NewModule("masked-memory")
				CurrentModule = module
				builder := GlobalCtxt.NewBuilder()
				defer module.Dispose()
				defer builder.Dispose()
				ptr := GlobalCtxt.PointerType(0)
				fn := llvm.AddFunction(module, "masked", llvm.FunctionType(GlobalCtxt.VoidType(), []llvm.Type{ptr, getLLVMType(typ)}, false))
				builder.SetInsertPointAtEnd(llvm.AddBasicBlock(fn, "entry"))
				address := &Value{ID: 1, Op: ssaop.OpArg, Type: types.NewPtr(typ)}
				mask := &Value{ID: 2, Op: ssaop.OpArg, Type: typ}
				mem := &Value{ID: 3, Op: ssaop.OpInitMem, Type: types.TypeMem}
				load := &Value{ID: 4, Op: []ssaop.Op{ssaop.OpLoadMasked8, ssaop.OpLoadMasked16, ssaop.OpLoadMasked32, ssaop.OpLoadMasked64}[i], Type: typ, Args: []*Value{address, mask, mem}}
				store := &Value{ID: 5, Op: []ssaop.Op{ssaop.OpStoreMasked8, ssaop.OpStoreMasked16, ssaop.OpStoreMasked32, ssaop.OpStoreMasked64}[i], Type: types.TypeMem, Aux: typ, Args: []*Value{address, mask, load, mem}}
				ctx := &LLVMFuncContext{F: &Func{Config: &Config{Arch: "amd64"}}, CPUFeatures: &llvmCPUFeaturePlan{floor: goCPUProfileX86AVX512}, Vs: map[ID]llvm.Value{1: fn.Param(0), 2: fn.Param(1)}, b: builder}
				ctx.GenLV(store)
				builder.CreateRetVoid()
				if err := llvm.VerifyModule(module, llvm.ReturnStatusAction); err != nil {
					t.Fatal(err)
				}
				ir := module.String()
				for _, name := range []string{"llvm.masked.load.", "llvm.masked.store.", "zeroinitializer"} {
					if !strings.Contains(ir, name) {
						t.Fatalf("missing %s:\n%s", name, ir)
					}
				}
				if strings.Contains(ir, "load <") || strings.Contains(ir, "store <") {
					t.Fatalf("unconditional memory access:\n%s", ir)
				}
			})
		}
	}
}

func TestLLVMSVEActiveLanes(t *testing.T) {
	oldTypes, oldModule := type2lTypes, CurrentModule
	type2lTypes = make(map[*types.Type]llvm.Type)
	defer func() { type2lTypes, CurrentModule = oldTypes, oldModule }()
	m := GlobalCtxt.NewModule("sve")
	CurrentModule = m
	b := GlobalCtxt.NewBuilder()
	defer m.Dispose()
	defer b.Dispose()
	vec := types.TypeVec256
	fn := llvm.AddFunction(m, "active", llvm.FunctionType(GlobalCtxt.VoidType(), []llvm.Type{GlobalCtxt.PointerType(0), getLLVMType(vec)}, false))
	b.SetInsertPointAtEnd(llvm.AddBasicBlock(fn, "entry"))
	ctx := &LLVMFuncContext{F: &Func{Config: &Config{Arch: "arm64"}}, Vs: map[ID]llvm.Value{1: fn.Param(0), 2: fn.Param(1)}, b: b}
	addr := &Value{ID: 1, Op: ssaop.OpArg, Type: types.NewPtr(vec)}
	x := &Value{ID: 2, Op: ssaop.OpArg, Type: vec}
	mem := &Value{ID: 3, Op: ssaop.OpInitMem, Type: types.TypeMem}
	active := &Value{ID: 4, Op: ssaop.OpMask8sAllTrue, Type: types.TypeMask}
	y := &Value{ID: 5, Op: ssaop.OpLoadMasked8, Type: vec, Args: []*Value{addr, active, mem}}
	hi := &Value{ID: 6, Op: ssaop.OpInterleaveHiInt8s, Type: vec, Args: []*Value{x, y}}
	cmp := &Value{ID: 7, Op: ssaop.OpEqualFloat32s, Type: types.TypeMask, Args: []*Value{x, y}}
	sel := &Value{ID: 8, Op: ssaop.OpIfElseFloat32s, Type: vec, Args: []*Value{hi, cmp, y}}
	ctx.GenLV(&Value{ID: 9, Op: ssaop.OpStoreMasked8, Type: types.TypeMem, Aux: vec, Args: []*Value{addr, active, sel, mem}})
	b.CreateRetVoid()
	if err := llvm.VerifyModule(m, llvm.ReturnStatusAction); err != nil {
		t.Fatal(err)
	}
	ir := m.String()
	for _, want := range []string{"0x04bf5020", goGCLeafFunctionAttr, "llvm.masked.load.", "llvm.masked.store.", "fcmp oeq", "shufflevector"} {
		if !strings.Contains(ir, want) {
			t.Fatalf("missing %s in SVE lowering:\n%s", want, ir)
		}
	}
}
