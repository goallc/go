// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !compiler_bootstrap

package ssa

import (
	"cmd/compile/internal/ssa/ssaop"
	"cmd/compile/internal/types"
	"fmt"
	"github.com/goallc/go-llvm"
	"strings"
	"testing"
)

// AuxInt stores imm8 as int8, including cases emitted by the dynamic-immediate
// jump table. LLVM's unsigned constant constructor requires the original byte.
func TestLLVMGeneratedSIMDCarrylessImmediate(t *testing.T) {
	oldTypes, oldModule := type2lTypes, CurrentModule
	type2lTypes = make(map[*types.Type]llvm.Type)
	defer func() { type2lTypes, CurrentModule = oldTypes, oldModule }()
	for i, typ := range []*types.Type{types.TypeVec128, types.TypeVec256, types.TypeVec512} {
		module := GlobalCtxt.NewModule("carryless-immediate")
		CurrentModule = module
		defer module.Dispose()
		builder := GlobalCtxt.NewBuilder()
		defer builder.Dispose()
		fn := llvm.AddFunction(module, "clmul", llvm.FunctionType(GlobalCtxt.VoidType(), nil, false))
		block := llvm.AddBasicBlock(fn, "entry")
		builder.SetInsertPointAtEnd(block)
		arg := &Value{ID: 1, Op: ssaop.OpArg, Type: typ}
		ctx := &LLVMFuncContext{F: &Func{Config: &Config{Arch: "amd64"}}, CPUFeatures: &llvmCPUFeaturePlan{}, Vs: map[ID]llvm.Value{1: llvm.ConstNull(getLLVMType(typ))}, b: builder}
		controls := []uint8{0, 17, 128, 255}
		for _, control := range controls {
			v := &Value{ID: 2, Op: []ssaop.Op{ssaop.OpcarrylessMultiplyUint64x2, ssaop.OpcarrylessMultiplyUint64x4, ssaop.OpcarrylessMultiplyUint64x8}[i], Type: typ, Args: []*Value{arg, arg}, AuxInt: int64(int8(control))}
			ctx.lowerGeneratedSIMD(v)
		}
		builder.CreateRetVoid()
		if err := llvm.VerifyModule(module, llvm.ReturnStatusAction); err != nil {
			t.Fatal(err)
		}
		var got []uint8
		for inst := block.FirstInstruction(); !inst.IsNil(); inst = llvm.NextInstruction(inst) {
			if !inst.IsACallInst().IsNil() && strings.HasPrefix(inst.CalledValue().Name(), "llvm.x86.pclmulqdq") {
				got = append(got, uint8(inst.Operand(2).ZExtValue()))
			}
		}
		if fmt.Sprint(got) != fmt.Sprint(controls) {
			t.Fatalf("%v: immediate bytes %v, want %v", typ, got, controls)
		}
	}
}

// Reference routing builds source groups explicitly, independently of the
// lowering's per-output mask arithmetic.
func immediateShuffleReference(family string, bits, n, control int) []uint64 {
	x, y := make([]uint64, n), make([]uint64, n)
	for i := range x {
		x[i], y[i] = uint64(i+1), uint64(n+i+1)
	}
	out := append([]uint64(nil), x...)
	group := 128 / bits
	if family == "ConcatPermute128Scalars" {
		sources := append(x, y...)
		for half := 0; half < 2; half++ {
			c := control >> (4 * half)
			if c&8 != 0 {
				clear(out[half*group : (half+1)*group])
				continue
			}
			copy(out[half*group:], sources[(c&3)*group:((c&3)+1)*group])
		}
		return out
	}
	for base := 0; base < n; base += group {
		left, right := x[base:base+group], y[base:base+group]
		switch {
		case strings.HasPrefix(family, "ConcatShiftBytesRight"):
			src := append(append(append([]uint64(nil), right...), left...), make([]uint64, 256+group)...)
			copy(out[base:base+group], src[control:control+group])
		case strings.HasPrefix(family, "concatSelectedConstant"):
			selectors := control
			if bits == 64 {
				selectors >>= base
			}
			field, mask := 2, 3
			if bits == 64 {
				field, mask = 1, 1
			}
			for j := 0; j < group; j++ {
				src := left
				if j >= group/2 {
					src = right
				}
				out[base+j] = src[selectors&mask]
				selectors >>= field
			}
		default:
			offset := 0
			if strings.Contains(family, "Hi") {
				offset = 4
			}
			selectors := control
			for j := 0; j < 4; j++ {
				out[base+offset+j] = left[offset+(selectors&3)]
				selectors >>= 2
			}
		}
	}
	return out
}

func TestLLVMGeneratedSIMDImmediateShuffles(t *testing.T) {
	oldTypes, oldModule := type2lTypes, CurrentModule
	type2lTypes = make(map[*types.Type]llvm.Type)
	defer func() { type2lTypes, CurrentModule = oldTypes, oldModule }()
	tests := []struct {
		op                 ssaop.Op
		family, kind       string
		bits, lanes, arity int
		arches             string
	}{
		{ssaop.OpconcatPermute128ScalarsFloat32x8, "ConcatPermute128Scalars", "float", 32, 8, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsFloat64x4, "ConcatPermute128Scalars", "float", 64, 4, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsInt8x32, "ConcatPermute128Scalars", "int", 8, 32, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsInt16x16, "ConcatPermute128Scalars", "int", 16, 16, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsInt32x8, "ConcatPermute128Scalars", "int", 32, 8, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsInt64x4, "ConcatPermute128Scalars", "int", 64, 4, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsUint8x32, "ConcatPermute128Scalars", "uint", 8, 32, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsUint16x16, "ConcatPermute128Scalars", "uint", 16, 16, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsUint32x8, "ConcatPermute128Scalars", "uint", 32, 8, 2, "amd64"},
		{ssaop.OpconcatPermute128ScalarsUint64x4, "ConcatPermute128Scalars", "uint", 64, 4, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsFloat32x8, "ConcatPermute128Scalars", "float", 32, 8, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsFloat64x4, "ConcatPermute128Scalars", "float", 64, 4, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsInt8x32, "ConcatPermute128Scalars", "int", 8, 32, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsInt16x16, "ConcatPermute128Scalars", "int", 16, 16, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsInt32x8, "ConcatPermute128Scalars", "int", 32, 8, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsInt64x4, "ConcatPermute128Scalars", "int", 64, 4, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsUint8x32, "ConcatPermute128Scalars", "uint", 8, 32, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsUint16x16, "ConcatPermute128Scalars", "uint", 16, 16, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsUint32x8, "ConcatPermute128Scalars", "uint", 32, 8, 2, "amd64"},
		{ssaop.OpConcatPermute128ScalarsUint64x4, "ConcatPermute128Scalars", "uint", 64, 4, 2, "amd64"},
		{ssaop.OpConcatWindowGroupedUint8x32, "ConcatShiftBytesRightGrouped", "uint", 8, 32, 2, "amd64"},
		{ssaop.OpConcatWindowGroupedUint8x64, "ConcatShiftBytesRightGrouped", "uint", 8, 64, 2, "amd64"},
		{ssaop.OpConcatWindowUint8x16, "ConcatShiftBytesRight", "uint", 8, 16, 2, "amd64,arm64"},
		{ssaop.OpconcatSelectedConstantFloat32x4, "concatSelectedConstant", "float", 32, 4, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantFloat64x2, "concatSelectedConstant", "float", 64, 2, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedFloat32x8, "concatSelectedConstantGrouped", "float", 32, 8, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedFloat32x16, "concatSelectedConstantGrouped", "float", 32, 16, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedFloat64x4, "concatSelectedConstantGrouped", "float", 64, 4, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedFloat64x8, "concatSelectedConstantGrouped", "float", 64, 8, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedInt32x8, "concatSelectedConstantGrouped", "int", 32, 8, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedInt32x16, "concatSelectedConstantGrouped", "int", 32, 16, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedInt64x4, "concatSelectedConstantGrouped", "int", 64, 4, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedInt64x8, "concatSelectedConstantGrouped", "int", 64, 8, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedUint32x8, "concatSelectedConstantGrouped", "uint", 32, 8, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedUint32x16, "concatSelectedConstantGrouped", "uint", 32, 16, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedUint64x4, "concatSelectedConstantGrouped", "uint", 64, 4, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantGroupedUint64x8, "concatSelectedConstantGrouped", "uint", 64, 8, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantInt32x4, "concatSelectedConstant", "int", 32, 4, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantInt64x2, "concatSelectedConstant", "int", 64, 2, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantUint32x4, "concatSelectedConstant", "uint", 32, 4, 2, "amd64"},
		{ssaop.OpconcatSelectedConstantUint64x2, "concatSelectedConstant", "uint", 64, 2, 2, "amd64"},
		{ssaop.OppermuteScalarsGroupedInt32x8, "permuteScalarsGrouped", "int", 32, 8, 1, "amd64"},
		{ssaop.OppermuteScalarsGroupedInt32x16, "permuteScalarsGrouped", "int", 32, 16, 1, "amd64"},
		{ssaop.OppermuteScalarsGroupedUint32x8, "permuteScalarsGrouped", "uint", 32, 8, 1, "amd64"},
		{ssaop.OppermuteScalarsGroupedUint32x16, "permuteScalarsGrouped", "uint", 32, 16, 1, "amd64"},
		{ssaop.OppermuteScalarsHiGroupedInt16x16, "permuteScalarsHiGrouped", "int", 16, 16, 1, "amd64"},
		{ssaop.OppermuteScalarsHiGroupedInt16x32, "permuteScalarsHiGrouped", "int", 16, 32, 1, "amd64"},
		{ssaop.OppermuteScalarsHiGroupedUint16x16, "permuteScalarsHiGrouped", "uint", 16, 16, 1, "amd64"},
		{ssaop.OppermuteScalarsHiGroupedUint16x32, "permuteScalarsHiGrouped", "uint", 16, 32, 1, "amd64"},
		{ssaop.OppermuteScalarsHiInt16x8, "permuteScalarsHi", "int", 16, 8, 1, "amd64"},
		{ssaop.OppermuteScalarsHiUint16x8, "permuteScalarsHi", "uint", 16, 8, 1, "amd64"},
		{ssaop.OppermuteScalarsInt32x4, "permuteScalars", "int", 32, 4, 1, "amd64"},
		{ssaop.OppermuteScalarsLoGroupedInt16x16, "permuteScalarsLoGrouped", "int", 16, 16, 1, "amd64"},
		{ssaop.OppermuteScalarsLoGroupedInt16x32, "permuteScalarsLoGrouped", "int", 16, 32, 1, "amd64"},
		{ssaop.OppermuteScalarsLoGroupedUint16x16, "permuteScalarsLoGrouped", "uint", 16, 16, 1, "amd64"},
		{ssaop.OppermuteScalarsLoGroupedUint16x32, "permuteScalarsLoGrouped", "uint", 16, 32, 1, "amd64"},
		{ssaop.OppermuteScalarsLoInt16x8, "permuteScalarsLo", "int", 16, 8, 1, "amd64"},
		{ssaop.OppermuteScalarsLoUint16x8, "permuteScalarsLo", "uint", 16, 8, 1, "amd64"},
		{ssaop.OppermuteScalarsUint32x4, "permuteScalars", "uint", 32, 4, 1, "amd64"},
	}
	seen := make(map[ssaop.Op]bool)
	for _, test := range tests {
		seen[test.op] = true
		for _, arch := range strings.Split(test.arches, ",") {
			for _, carrier := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/carrier=%v", test.op, arch, carrier), func(t *testing.T) {
					kinds := map[string]map[int]types.Kind{
						"int":   {8: types.TINT8, 16: types.TINT16, 32: types.TINT32, 64: types.TINT64},
						"uint":  {8: types.TUINT8, 16: types.TUINT16, 32: types.TUINT32, 64: types.TUINT64},
						"float": {32: types.TFLOAT32, 64: types.TFLOAT64},
					}
					vector := llvmTestSIMDType("immediate-vector", types.Types[kinds[test.kind][test.bits]], int64(test.lanes))
					resultType := getLLVMType(vector)
					if carrier {
						vector = map[int]*types.Type{128: types.TypeVec128, 256: types.TypeVec256, 512: types.TypeVec512}[test.bits*test.lanes]
					}
					typ := getLLVMType(vector)
					integer := GlobalCtxt.IntType(test.bits)
					integerVector := llvm.VectorType(integer, test.lanes)
					module := GlobalCtxt.NewModule("immediate-shuffle")
					CurrentModule = module
					builder := GlobalCtxt.NewBuilder()
					defer module.Dispose()
					defer builder.Dispose()
					max := 256
					if arch == "arm64" {
						max = 16
					}
					for control := 0; control < max; control++ {
						fn := llvm.AddFunction(module, fmt.Sprintf("shuffle%d", control), llvm.FunctionType(resultType, nil, false))
						builder.SetInsertPointAtEnd(llvm.AddBasicBlock(fn, "entry"))
						ctx := &LLVMFuncContext{F: &Func{Config: &Config{Arch: arch}, Entry: &Block{CPUfeatures: CPUavx | CPUavx2 | CPUavx512}}, Vs: make(map[ID]llvm.Value), b: builder}
						ctx.CPUFeatures = llvmPlanCPUFeatures(ctx.F)
						args := make([]*Value, test.arity)
						for side := range args {
							args[side] = &Value{ID: ID(side + 1), Op: ssaop.OpArg, Type: vector}
							values := make([]llvm.Value, test.lanes)
							for i := range values {
								values[i] = llvm.ConstInt(integer, uint64(side*test.lanes+i+1), false)
							}
							ctx.Vs[args[side].ID] = llvm.ConstBitCast(llvm.ConstVector(values, false), typ)
						}
						v := &Value{ID: 3, Op: test.op, Type: vector, Args: args, AuxInt: int64(int8(control))}
						result := ctx.GenLV(v)
						builder.CreateRet(result)
						result = llvm.ConstBitCast(result, integerVector)
						want := immediateShuffleReference(test.family, test.bits, test.lanes, control)
						for i, expected := range want {
							got := llvm.ConstExtractElement(result, llvm.ConstInt(GlobalCtxt.Int32Type(), uint64(i), false))
							if got.IsAConstantInt().IsNil() || got.ZExtValue() != expected {
								t.Fatalf("control=%#x lane=%d got=%s want=%d", control, i, got.String(), expected)
							}
						}
					}
					if err := llvm.VerifyModule(module, llvm.ReturnStatusAction); err != nil {
						t.Fatal(err)
					}
					ir := module.String()
					for _, forbidden := range []string{" poison", " undef", "@llvm.x86.", "@llvm.aarch64."} {
						if strings.Contains(ir, forbidden) {
							t.Fatalf("unexpected %s in IR", forbidden)
						}
					}
				})
			}
		}
	}
	for op := ssaop.Op(0); int(op) < len(goALLCSIMDOpcodeIndex); op++ {
		info, ok := goALLCSIMDInfo(op)
		if ok && info.lowering >= goALLCSIMDLowerPermute32_128 && info.lowering <= goALLCSIMDLowerConcatShiftBytes128 && !seen[op] {
			t.Errorf("missing immediate shuffle test for %s", op)
		}
	}
}
