// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssacompile

import (
	"cmd/compile/internal/ssa"
	"cmd/compile/internal/ssa/ssaop"
)

// LLVM keeps aggregate arguments intact instead of running expandCalls.
// Expose the components of arguments copied into locals so the ordinary
// decompose builtin rules can split the stores before decompose addr.
func llvmLocalArgStores(f *ssa.Func) {
	t := &f.Config.Types
	for _, b := range f.Blocks {
		for _, v := range b.Values {
			if v.Op != ssaop.OpStore || v.Args[1].Op != ssaop.OpArg {
				continue
			}
			dst := v.Args[0]
			for dst.Op == ssaop.OpOffPtr {
				dst = dst.Args[0]
			}
			if dst.Op != ssaop.OpLocalAddr {
				continue
			}
			x := v.Args[1]
			switch {
			case x.Type.IsSlice():
				ptr := b.NewValue1(v.Pos, ssaop.OpSlicePtr, x.Type.Elem().PtrTo(), x)
				n := b.NewValue1(v.Pos, ssaop.OpSliceLen, t.Int, x)
				c := b.NewValue1(v.Pos, ssaop.OpSliceCap, t.Int, x)
				v.SetArg(1, b.NewValue3(v.Pos, ssaop.OpSliceMake, x.Type, ptr, n, c))
			case x.Type.IsInterface():
				tab := b.NewValue1(v.Pos, ssaop.OpITab, t.Uintptr, x)
				data := b.NewValue1(v.Pos, ssaop.OpIData, t.BytePtr, x)
				v.SetArg(1, b.NewValue2(v.Pos, ssaop.OpIMake, x.Type, tab, data))
			case x.Type.IsString():
				ptr := b.NewValue1(v.Pos, ssaop.OpStringPtr, t.BytePtr, x)
				n := b.NewValue1(v.Pos, ssaop.OpStringLen, t.Int, x)
				v.SetArg(1, b.NewValue2(v.Pos, ssaop.OpStringMake, x.Type, ptr, n))
			}
		}
	}
}
