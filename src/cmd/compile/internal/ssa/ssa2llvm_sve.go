// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build !compiler_bootstrap

package ssa

import (
	"cmd/compile/internal/ssa/ssaop"
	"strconv"
	"strings"

	"github.com/goallc/go-llvm"
)

// archsimd supports SVE only for VL=16 and VL=32. Keep its fixed ABI
// storage and use the hardware length for memory accesses, predicates,
// permutations and reductions. RDVL must not be hoisted above the CPU guard.
func (c *LLVMFuncContext) sveBytes() llvm.Value {
	sig := llvm.FunctionType(GlobalCtxt.Int64Type(), nil, false)
	// RDVL X0, #1. Use the encoding so baseline arm64 needs no +sve.
	asm := llvm.InlineAsm(sig, ".inst 0x04bf5020", "={x0}", true, false, llvm.InlineAsmDialectATT, false)
	call := c.b.CreateCall(sig, asm, nil, "vl")
	markLLVMGCLeafCall(call)
	return call
}

func (c *LLVMFuncContext) lowerSVE(v *Value) (llvm.Value, bool) {
	b := c.b
	i64 := GlobalCtxt.Int64Type()
	k := func(n uint64) llvm.Value { return llvm.ConstInt(i64, n, false) }
	arg := func(i int) llvm.Value { return c.GenLV(v.Args[i]) }
	switch v.Op {
	case ssaop.OpScalableVectorLen:
		return c.sveBytes(), true
	case ssaop.OpCount8s:
		return b.CreateSub(b.CreateShl(k(1), arg(0), ""), k(1), ""), true
	case ssaop.OpLoadMasked8, ssaop.OpStoreMasked8:
		ptr := c.llvmAddressPointer(v, arg(0), v.Args[0].Type, "")
		vec := llvm.VectorType(GlobalCtxt.Int8Type(), 32)
		mask := b.CreateBitCast(b.CreateTrunc(arg(1), GlobalCtxt.Int32Type(), ""), llvm.VectorType(GlobalCtxt.Int1Type(), 32), "")
		if v.Op == ssaop.OpStoreMasked8 {
			fn := getLLVMIntrinsicDeclaration("llvm.masked.store", vec, ptr.Type())
			return b.CreateCall(fn.GlobalValueType(), fn, []llvm.Value{b.CreateBitCast(arg(2), vec, ""), ptr, mask}, ""), true
		}
		fn := getLLVMIntrinsicDeclaration("llvm.masked.load", vec, ptr.Type())
		x := b.CreateCall(fn.GlobalValueType(), fn, []llvm.Value{ptr, mask, llvm.ConstNull(vec)}, "")
		return b.CreateBitCast(x, getLLVMType(v.Type), ""), true
	}
	name := v.Op.String()
	if width, op, ok := strings.Cut(strings.TrimPrefix(name, "Mask"), "s"); ok && strings.HasPrefix(name, "Mask") {
		switch width {
		case "8", "16", "32", "64":
			bits, _ := strconv.Atoi(width)
			return c.svePredicate(v, op, uint64(bits/8)), true
		}
	}
	if !strings.HasSuffix(name, "s") {
		return llvm.Value{}, false
	}
	var op string
	var bits int
	var fp, signed bool
	for _, kind := range []string{"Float", "Int", "Uint"} {
		i := strings.LastIndex(name, kind)
		if i < 0 {
			continue
		}
		width, err := strconv.Atoi(name[i+len(kind) : len(name)-1])
		if err != nil {
			continue
		}
		op, bits, fp, signed = name[:i], width, kind == "Float", kind == "Int"
		break
	}
	if bits != 8 && bits != 16 && bits != 32 && bits != 64 {
		return llvm.Value{}, false
	}
	n := 256 / bits
	lane := GlobalCtxt.IntType(bits)
	if fp {
		lane = GlobalCtxt.FloatType()
		if bits == 64 {
			lane = GlobalCtxt.DoubleType()
		}
	}
	vec := llvm.VectorType(lane, n)
	asVec := func(i int) llvm.Value { return b.CreateBitCast(arg(i), vec, "") }
	splat := func(x llvm.Value) llvm.Value {
		t := llvm.VectorType(x.Type(), n)
		a := b.CreateInsertElement(llvm.Undef(t), x, k(0), "")
		return b.CreateShuffleVector(a, llvm.Undef(t), llvmVectorShuffleMask(make([]uint64, n)...), "")
	}
	if op == "Broadcast" {
		return splat(arg(0)), true
	}
	x := asVec(0)
	if op == "Elem" {
		return b.CreateExtractElement(x, arg(1), ""), true
	}
	full := func() llvm.Value { return b.CreateICmp(llvm.IntEQ, c.sveBytes(), k(32), "") }
	call := func(id string, args ...llvm.Value) llvm.Value {
		fn := getLLVMIntrinsicDeclaration("llvm."+id, args[0].Type())
		return b.CreateCall(fn.GlobalValueType(), fn, args, "")
	}
	sign := "u"
	if signed {
		sign = "s"
	}
	if strings.HasPrefix(op, "Reduce") {
		// Pair neighbouring lanes, preserving the specified FP sum order.
		var half llvm.Value
		for m := n; m > 1; m /= 2 {
			a, d := make([]uint64, m/2), make([]uint64, m/2)
			for i := range a {
				a[i], d[i] = uint64(2*i), uint64(2*i+1)
			}
			l := b.CreateShuffleVector(x, x, llvmVectorShuffleMask(a...), "")
			r := b.CreateShuffleVector(x, x, llvmVectorShuffleMask(d...), "")
			switch op {
			case "ReduceSum":
				if fp {
					x = b.CreateFAdd(l, r, "")
				} else {
					x = b.CreateAdd(l, r, "")
				}
			case "ReduceMin", "ReduceMax":
				id := strings.ToLower(op[6:])
				if fp {
					id += "imum"
				} else {
					id = sign + id
				}
				x = call(id, l, r)
			}
			if m == 4 {
				half = b.CreateExtractElement(x, k(0), "")
			}
		}
		return b.CreateSelect(full(), b.CreateExtractElement(x, k(0), ""), half, ""), true
	}
	switch op {
	case "Abs":
		if fp {
			return call("fabs", x), true
		}
		return call("abs", x, llvm.ConstNull(GlobalCtxt.Int1Type())), true
	case "Neg":
		if fp {
			return b.CreateFNeg(x, ""), true
		}
		return b.CreateNeg(x, ""), true
	case "Not":
		return b.CreateNot(x, ""), true
	case "OnesCount":
		return call("ctpop", x), true
	case "Round":
		return call("roundeven", x), true
	case "Ceil", "Floor", "Trunc", "Sqrt":
		return call(strings.ToLower(op), x), true
	case "ConvertToInt32":
		fn := getLLVMIntrinsicDeclaration("llvm.fptosi.sat", llvm.VectorType(GlobalCtxt.Int32Type(), n), vec)
		return b.CreateCall(fn.GlobalValueType(), fn, []llvm.Value{x}, ""), true
	case "IfElse":
		idx := make([]uint64, n)
		for i := range idx {
			idx[i] = uint64(i * bits / 8)
		}
		p := b.CreateBitCast(arg(1), llvm.VectorType(GlobalCtxt.Int1Type(), 64), "")
		return b.CreateSelect(b.CreateShuffleVector(p, p, llvmVectorShuffleMask(idx...), ""), x, asVec(2), ""), true
	case "ShiftLeft", "ShiftRight", "ShiftAllLeft", "ShiftAllRight":
		var count llvm.Value
		if strings.HasPrefix(op, "ShiftAll") {
			s := arg(1)
			s = b.CreateSelect(b.CreateICmp(llvm.IntUGT, s, k(uint64(bits)), ""), k(uint64(bits)), s, "")
			if bits < 64 {
				s = b.CreateTrunc(s, lane, "")
			}
			count = splat(s)
		} else {
			count = asVec(1)
		}
		limit := llvmSIMDIntegerSplat(lane, n, uint64(bits-1))
		ok := b.CreateICmp(llvm.IntULE, count, limit, "")
		count = b.CreateSelect(ok, count, limit, "")
		if strings.HasSuffix(op, "Left") {
			x = b.CreateShl(x, count, "")
		} else if signed {
			return b.CreateAShr(x, count, ""), true
		} else {
			x = b.CreateLShr(x, count, "")
		}
		return b.CreateSelect(ok, x, llvm.ConstNull(vec), ""), true
	}
	y := asVec(1)
	switch op {
	case "Add":
		if fp {
			return b.CreateFAdd(x, y, ""), true
		}
		return b.CreateAdd(x, y, ""), true
	case "Sub":
		if fp {
			return b.CreateFSub(x, y, ""), true
		}
		return b.CreateSub(x, y, ""), true
	case "Mul":
		if fp {
			return b.CreateFMul(x, y, ""), true
		}
		return b.CreateMul(x, y, ""), true
	case "MulAdd":
		if fp {
			return call("fma", y, asVec(2), x), true
		}
		return b.CreateAdd(x, b.CreateMul(y, asVec(2), ""), ""), true
	case "MulHigh":
		info := goALLCSIMDOpInfo{}
		if signed {
			info.lane = goALLCSIMDLaneInt
		}
		return c.simdMulHigh(v, info, lane, n, bits), true
	case "Div":
		if fp {
			return b.CreateFDiv(x, y, ""), true
		}
		zero := b.CreateICmp(llvm.IntEQ, y, llvm.ConstNull(vec), "")
		one := llvmSIMDIntegerSplat(lane, n, 1)
		y = b.CreateSelect(zero, one, y, "")
		if signed {
			// LLVM sdiv overflows for MinInt/-1. Wrapping negation does not.
			neg := b.CreateICmp(llvm.IntEQ, y, llvm.ConstAllOnes(vec), "")
			x = b.CreateSelect(neg, b.CreateNeg(x, ""), b.CreateSDiv(x, b.CreateSelect(neg, one, y, ""), ""), "")
		} else {
			x = b.CreateUDiv(x, y, "")
		}
		return b.CreateSelect(zero, llvm.ConstNull(vec), x, ""), true
	case "Min", "Max":
		id := strings.ToLower(op)
		if fp {
			return call(id+"imum", x, y), true
		}
		return call(sign+id, x, y), true
	case "AddSaturated", "SubSaturated":
		return call(sign+strings.ToLower(op[:3])+".sat", x, y), true
	case "And":
		return b.CreateAnd(x, y, ""), true
	case "AndNot":
		return b.CreateAnd(x, b.CreateNot(y, ""), ""), true
	case "Or":
		return b.CreateOr(x, y, ""), true
	case "Xor":
		return b.CreateXor(x, y, ""), true
	case "Greater", "GreaterEqual", "Equal", "NotEqual":
		// Each predicate occupies the low bit of the corresponding lane.
		var cmp llvm.Value
		if fp {
			p := map[string]llvm.FloatPredicate{"Greater": llvm.FloatOGT, "GreaterEqual": llvm.FloatOGE, "Equal": llvm.FloatOEQ, "NotEqual": llvm.FloatUNE}
			cmp = b.CreateFCmp(p[op], x, y, "")
		} else {
			p := map[string]llvm.IntPredicate{"Greater": llvm.IntUGT, "GreaterEqual": llvm.IntUGE, "Equal": llvm.IntEQ, "NotEqual": llvm.IntNE}
			if signed {
				p["Greater"], p["GreaterEqual"] = llvm.IntSGT, llvm.IntSGE
			}
			cmp = b.CreateICmp(p[op], x, y, "")
		}
		expanded := b.CreateZExt(cmp, llvm.VectorType(GlobalCtxt.IntType(bits/8), n), "")
		mask := b.CreateZExt(b.CreateBitCast(expanded, GlobalCtxt.Int32Type(), ""), i64, "")
		return b.CreateAnd(mask, b.CreateSub(b.CreateShl(k(1), c.sveBytes(), ""), k(1), ""), ""), true
	case "ConcatEven", "ConcatOdd", "InterleaveHi", "InterleaveLo":
		shuffle := func(length int) llvm.Value {
			idx := make([]uint64, n)
			for i := 0; i < length; i++ {
				var j int
				if strings.HasPrefix(op, "Concat") {
					j = i/(length/2)*n + 2*(i%(length/2))
					if op == "ConcatOdd" {
						j++
					}
				} else {
					j = (i%2)*n + i/2
					if op == "InterleaveHi" {
						j += length / 2
					}
				}
				idx[i] = uint64(j)
			}
			return b.CreateShuffleVector(x, y, llvmVectorShuffleMask(idx...), "")
		}
		return b.CreateSelect(full(), shuffle(n), shuffle(n/2), ""), true
	case "LookupOrZero":
		vl := b.CreateTrunc(c.sveBytes(), lane, "")
		z := llvm.ConstNull(vec)
		for i := 0; i < n; i++ {
			j := b.CreateExtractElement(y, k(uint64(i)), "")
			ok := b.CreateICmp(llvm.IntULT, j, vl, "")
			item := b.CreateExtractElement(x, b.CreateSelect(ok, j, llvm.ConstNull(lane), ""), "")
			z = b.CreateInsertElement(z, b.CreateSelect(ok, item, llvm.ConstNull(lane), ""), k(uint64(i)), "")
		}
		return z, true
	}
	return llvm.Value{}, false
}

// SVE predicates have one bit per byte. Only bit i*stride participates
// in lane i; padding bits and bits beyond VL must not affect the result.
func (c *LLVMFuncContext) svePredicate(v *Value, op string, stride uint64) llvm.Value {
	b := c.b
	i64 := GlobalCtxt.Int64Type()
	k := func(n uint64) llvm.Value { return llvm.ConstInt(i64, n, false) }
	vl := c.sveBytes()
	low := func(n llvm.Value) llvm.Value { return b.CreateSub(b.CreateShl(k(1), n, ""), k(1), "") }
	pattern := ^uint64(0) / ((1 << stride) - 1)
	active := b.CreateAnd(low(vl), k(pattern), "")
	if op == "AllTrue" {
		return active
	}
	x := c.GenLV(v.Args[0])
	if op == "FromCount" {
		x = b.CreateSelect(b.CreateICmp(llvm.IntSLT, x, k(0), ""), k(0), x, "")
		x = b.CreateSelect(b.CreateICmp(llvm.IntUGT, x, k(32/stride), ""), k(32/stride), x, "")
		return b.CreateAnd(low(b.CreateMul(x, k(stride), "")), active, "")
	}
	x = b.CreateAnd(x, active, "")
	switch op {
	case "Any":
		return b.CreateICmp(llvm.IntNE, x, k(0), "")
	case "None":
		return b.CreateICmp(llvm.IntEQ, x, k(0), "")
	case "All":
		return b.CreateICmp(llvm.IntEQ, x, active, "")
	case "Not":
		return b.CreateXor(x, active, "")
	case "First":
		return b.CreateAnd(x, b.CreateNeg(x, ""), "")
	case "TrailingZeros":
		fn := getLLVMIntrinsicDeclaration("llvm.cttz", i64)
		x = b.CreateOr(x, b.CreateShl(k(1), vl, ""), "")
		n := b.CreateCall(fn.GlobalValueType(), fn, []llvm.Value{x, llvm.ConstNull(GlobalCtxt.Int1Type())}, "")
		return b.CreateUDiv(n, k(stride), "")
	}
	y := b.CreateAnd(c.GenLV(v.Args[1]), active, "")
	switch op {
	case "Next":
		// Propagate the highest cursor bit down through the lower lanes.
		for shift := uint64(1); shift < 32; shift *= 2 {
			y = b.CreateOr(y, b.CreateLShr(y, k(shift), ""), "")
		}
		x = b.CreateAnd(x, b.CreateNot(y, ""), "")
		return b.CreateAnd(x, b.CreateNeg(x, ""), "")
	case "And":
		return b.CreateAnd(x, y, "")
	case "AndNot":
		return b.CreateAnd(x, b.CreateNot(y, ""), "")
	case "Or":
		return b.CreateOr(x, y, "")
	case "Xor":
		return b.CreateXor(x, y, "")
	}
	v.Fatalf("unknown SVE predicate %s", op)
	return llvm.Value{}
}
