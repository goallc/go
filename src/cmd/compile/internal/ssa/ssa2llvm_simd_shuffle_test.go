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

func TestLLVMGeneratedSIMDStaticShuffles(t *testing.T) {
	oldTypes, oldModule := type2lTypes, CurrentModule
	type2lTypes = make(map[*types.Type]llvm.Type)
	defer func() { type2lTypes, CurrentModule = oldTypes, oldModule }()
	tests := []struct {
		op                                         ssaop.Op
		kind                                       string
		bits, sourceLanes, otherLanes, resultLanes int
		arches, mask                               string
	}{
		{ssaop.OpHiFloat32x8, "float", 32, 8, 0, 4, "amd64", "<i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpHiFloat32x16, "float", 32, 16, 0, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpHiFloat64x4, "float", 64, 4, 0, 2, "amd64", "<i32 2, i32 3>"},
		{ssaop.OpHiFloat64x8, "float", 64, 8, 0, 4, "amd64", "<i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpHiInt8x32, "int", 8, 32, 0, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpHiInt8x64, "int", 8, 64, 0, 32, "amd64", "<i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47, i32 48, i32 49, i32 50, i32 51, i32 52, i32 53, i32 54, i32 55, i32 56, i32 57, i32 58, i32 59, i32 60, i32 61, i32 62, i32 63>"},
		{ssaop.OpHiInt16x16, "int", 16, 16, 0, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpHiInt16x32, "int", 16, 32, 0, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpHiInt32x8, "int", 32, 8, 0, 4, "amd64", "<i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpHiInt32x16, "int", 32, 16, 0, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpHiInt64x4, "int", 64, 4, 0, 2, "amd64", "<i32 2, i32 3>"},
		{ssaop.OpHiInt64x8, "int", 64, 8, 0, 4, "amd64", "<i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpHiUint8x32, "uint", 8, 32, 0, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpHiUint8x64, "uint", 8, 64, 0, 32, "amd64", "<i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47, i32 48, i32 49, i32 50, i32 51, i32 52, i32 53, i32 54, i32 55, i32 56, i32 57, i32 58, i32 59, i32 60, i32 61, i32 62, i32 63>"},
		{ssaop.OpHiUint16x16, "uint", 16, 16, 0, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpHiUint16x32, "uint", 16, 32, 0, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpHiUint32x8, "uint", 32, 8, 0, 4, "amd64", "<i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpHiUint32x16, "uint", 32, 16, 0, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpHiUint64x4, "uint", 64, 4, 0, 2, "amd64", "<i32 2, i32 3>"},
		{ssaop.OpHiUint64x8, "uint", 64, 8, 0, 4, "amd64", "<i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpLoFloat32x8, "float", 32, 8, 0, 4, "amd64", "<i32 0, i32 1, i32 2, i32 3>"},
		{ssaop.OpLoFloat32x16, "float", 32, 16, 0, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpLoFloat64x4, "float", 64, 4, 0, 2, "amd64", "<i32 0, i32 1>"},
		{ssaop.OpLoFloat64x8, "float", 64, 8, 0, 4, "amd64", "<i32 0, i32 1, i32 2, i32 3>"},
		{ssaop.OpLoInt8x32, "int", 8, 32, 0, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpLoInt8x64, "int", 8, 64, 0, 32, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpLoInt16x16, "int", 16, 16, 0, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpLoInt16x32, "int", 16, 32, 0, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpLoInt32x8, "int", 32, 8, 0, 4, "amd64", "<i32 0, i32 1, i32 2, i32 3>"},
		{ssaop.OpLoInt32x16, "int", 32, 16, 0, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpLoInt64x4, "int", 64, 4, 0, 2, "amd64", "<i32 0, i32 1>"},
		{ssaop.OpLoInt64x8, "int", 64, 8, 0, 4, "amd64", "<i32 0, i32 1, i32 2, i32 3>"},
		{ssaop.OpLoUint8x32, "uint", 8, 32, 0, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpLoUint8x64, "uint", 8, 64, 0, 32, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpLoUint16x16, "uint", 16, 16, 0, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpLoUint16x32, "uint", 16, 32, 0, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpLoUint32x8, "uint", 32, 8, 0, 4, "amd64", "<i32 0, i32 1, i32 2, i32 3>"},
		{ssaop.OpLoUint32x16, "uint", 32, 16, 0, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpLoUint64x4, "uint", 64, 4, 0, 2, "amd64", "<i32 0, i32 1>"},
		{ssaop.OpLoUint64x8, "uint", 64, 8, 0, 4, "amd64", "<i32 0, i32 1, i32 2, i32 3>"},
		{ssaop.OpInterleaveHiInt16x8, "int", 16, 8, 8, 8, "amd64,arm64", "<i32 4, i32 12, i32 5, i32 13, i32 6, i32 14, i32 7, i32 15>"},
		{ssaop.OpInterleaveHiInt32x4, "int", 32, 4, 4, 4, "amd64,arm64", "<i32 2, i32 6, i32 3, i32 7>"},
		{ssaop.OpInterleaveHiInt64x2, "int", 64, 2, 2, 2, "amd64,arm64", "<i32 1, i32 3>"},
		{ssaop.OpInterleaveHiUint16x8, "uint", 16, 8, 8, 8, "amd64,arm64", "<i32 4, i32 12, i32 5, i32 13, i32 6, i32 14, i32 7, i32 15>"},
		{ssaop.OpInterleaveHiUint32x4, "uint", 32, 4, 4, 4, "amd64,arm64", "<i32 2, i32 6, i32 3, i32 7>"},
		{ssaop.OpInterleaveHiUint64x2, "uint", 64, 2, 2, 2, "amd64,arm64", "<i32 1, i32 3>"},
		{ssaop.OpinterleaveHiGroupedInt8x32, "int", 8, 32, 32, 32, "amd64", "<i32 8, i32 40, i32 9, i32 41, i32 10, i32 42, i32 11, i32 43, i32 12, i32 44, i32 13, i32 45, i32 14, i32 46, i32 15, i32 47, i32 24, i32 56, i32 25, i32 57, i32 26, i32 58, i32 27, i32 59, i32 28, i32 60, i32 29, i32 61, i32 30, i32 62, i32 31, i32 63>"},
		{ssaop.OpinterleaveLoGroupedInt8x32, "int", 8, 32, 32, 32, "amd64", "<i32 0, i32 32, i32 1, i32 33, i32 2, i32 34, i32 3, i32 35, i32 4, i32 36, i32 5, i32 37, i32 6, i32 38, i32 7, i32 39, i32 16, i32 48, i32 17, i32 49, i32 18, i32 50, i32 19, i32 51, i32 20, i32 52, i32 21, i32 53, i32 22, i32 54, i32 23, i32 55>"},
		{ssaop.OpinterleaveHiGroupedInt8x64, "int", 8, 64, 64, 64, "amd64", "<i32 8, i32 72, i32 9, i32 73, i32 10, i32 74, i32 11, i32 75, i32 12, i32 76, i32 13, i32 77, i32 14, i32 78, i32 15, i32 79, i32 24, i32 88, i32 25, i32 89, i32 26, i32 90, i32 27, i32 91, i32 28, i32 92, i32 29, i32 93, i32 30, i32 94, i32 31, i32 95, i32 40, i32 104, i32 41, i32 105, i32 42, i32 106, i32 43, i32 107, i32 44, i32 108, i32 45, i32 109, i32 46, i32 110, i32 47, i32 111, i32 56, i32 120, i32 57, i32 121, i32 58, i32 122, i32 59, i32 123, i32 60, i32 124, i32 61, i32 125, i32 62, i32 126, i32 63, i32 127>"},
		{ssaop.OpinterleaveLoGroupedInt8x64, "int", 8, 64, 64, 64, "amd64", "<i32 0, i32 64, i32 1, i32 65, i32 2, i32 66, i32 3, i32 67, i32 4, i32 68, i32 5, i32 69, i32 6, i32 70, i32 7, i32 71, i32 16, i32 80, i32 17, i32 81, i32 18, i32 82, i32 19, i32 83, i32 20, i32 84, i32 21, i32 85, i32 22, i32 86, i32 23, i32 87, i32 32, i32 96, i32 33, i32 97, i32 34, i32 98, i32 35, i32 99, i32 36, i32 100, i32 37, i32 101, i32 38, i32 102, i32 39, i32 103, i32 48, i32 112, i32 49, i32 113, i32 50, i32 114, i32 51, i32 115, i32 52, i32 116, i32 53, i32 117, i32 54, i32 118, i32 55, i32 119>"},
		{ssaop.OpinterleaveHiGroupedUint8x32, "uint", 8, 32, 32, 32, "amd64", "<i32 8, i32 40, i32 9, i32 41, i32 10, i32 42, i32 11, i32 43, i32 12, i32 44, i32 13, i32 45, i32 14, i32 46, i32 15, i32 47, i32 24, i32 56, i32 25, i32 57, i32 26, i32 58, i32 27, i32 59, i32 28, i32 60, i32 29, i32 61, i32 30, i32 62, i32 31, i32 63>"},
		{ssaop.OpinterleaveLoGroupedUint8x32, "uint", 8, 32, 32, 32, "amd64", "<i32 0, i32 32, i32 1, i32 33, i32 2, i32 34, i32 3, i32 35, i32 4, i32 36, i32 5, i32 37, i32 6, i32 38, i32 7, i32 39, i32 16, i32 48, i32 17, i32 49, i32 18, i32 50, i32 19, i32 51, i32 20, i32 52, i32 21, i32 53, i32 22, i32 54, i32 23, i32 55>"},
		{ssaop.OpinterleaveHiGroupedUint8x64, "uint", 8, 64, 64, 64, "amd64", "<i32 8, i32 72, i32 9, i32 73, i32 10, i32 74, i32 11, i32 75, i32 12, i32 76, i32 13, i32 77, i32 14, i32 78, i32 15, i32 79, i32 24, i32 88, i32 25, i32 89, i32 26, i32 90, i32 27, i32 91, i32 28, i32 92, i32 29, i32 93, i32 30, i32 94, i32 31, i32 95, i32 40, i32 104, i32 41, i32 105, i32 42, i32 106, i32 43, i32 107, i32 44, i32 108, i32 45, i32 109, i32 46, i32 110, i32 47, i32 111, i32 56, i32 120, i32 57, i32 121, i32 58, i32 122, i32 59, i32 123, i32 60, i32 124, i32 61, i32 125, i32 62, i32 126, i32 63, i32 127>"},
		{ssaop.OpinterleaveLoGroupedUint8x64, "uint", 8, 64, 64, 64, "amd64", "<i32 0, i32 64, i32 1, i32 65, i32 2, i32 66, i32 3, i32 67, i32 4, i32 68, i32 5, i32 69, i32 6, i32 70, i32 7, i32 71, i32 16, i32 80, i32 17, i32 81, i32 18, i32 82, i32 19, i32 83, i32 20, i32 84, i32 21, i32 85, i32 22, i32 86, i32 23, i32 87, i32 32, i32 96, i32 33, i32 97, i32 34, i32 98, i32 35, i32 99, i32 36, i32 100, i32 37, i32 101, i32 38, i32 102, i32 39, i32 103, i32 48, i32 112, i32 49, i32 113, i32 50, i32 114, i32 51, i32 115, i32 52, i32 116, i32 53, i32 117, i32 54, i32 118, i32 55, i32 119>"},
		{ssaop.OpinterleaveHiGroupedInt16x16, "int", 16, 16, 16, 16, "amd64", "<i32 4, i32 20, i32 5, i32 21, i32 6, i32 22, i32 7, i32 23, i32 12, i32 28, i32 13, i32 29, i32 14, i32 30, i32 15, i32 31>"},
		{ssaop.OpinterleaveHiGroupedInt16x32, "int", 16, 32, 32, 32, "amd64", "<i32 4, i32 36, i32 5, i32 37, i32 6, i32 38, i32 7, i32 39, i32 12, i32 44, i32 13, i32 45, i32 14, i32 46, i32 15, i32 47, i32 20, i32 52, i32 21, i32 53, i32 22, i32 54, i32 23, i32 55, i32 28, i32 60, i32 29, i32 61, i32 30, i32 62, i32 31, i32 63>"},
		{ssaop.OpinterleaveHiGroupedInt32x8, "int", 32, 8, 8, 8, "amd64", "<i32 2, i32 10, i32 3, i32 11, i32 6, i32 14, i32 7, i32 15>"},
		{ssaop.OpinterleaveHiGroupedInt32x16, "int", 32, 16, 16, 16, "amd64", "<i32 2, i32 18, i32 3, i32 19, i32 6, i32 22, i32 7, i32 23, i32 10, i32 26, i32 11, i32 27, i32 14, i32 30, i32 15, i32 31>"},
		{ssaop.OpinterleaveHiGroupedInt64x4, "int", 64, 4, 4, 4, "amd64", "<i32 1, i32 5, i32 3, i32 7>"},
		{ssaop.OpinterleaveHiGroupedInt64x8, "int", 64, 8, 8, 8, "amd64", "<i32 1, i32 9, i32 3, i32 11, i32 5, i32 13, i32 7, i32 15>"},
		{ssaop.OpinterleaveHiGroupedUint16x16, "uint", 16, 16, 16, 16, "amd64", "<i32 4, i32 20, i32 5, i32 21, i32 6, i32 22, i32 7, i32 23, i32 12, i32 28, i32 13, i32 29, i32 14, i32 30, i32 15, i32 31>"},
		{ssaop.OpinterleaveHiGroupedUint16x32, "uint", 16, 32, 32, 32, "amd64", "<i32 4, i32 36, i32 5, i32 37, i32 6, i32 38, i32 7, i32 39, i32 12, i32 44, i32 13, i32 45, i32 14, i32 46, i32 15, i32 47, i32 20, i32 52, i32 21, i32 53, i32 22, i32 54, i32 23, i32 55, i32 28, i32 60, i32 29, i32 61, i32 30, i32 62, i32 31, i32 63>"},
		{ssaop.OpinterleaveHiGroupedUint32x8, "uint", 32, 8, 8, 8, "amd64", "<i32 2, i32 10, i32 3, i32 11, i32 6, i32 14, i32 7, i32 15>"},
		{ssaop.OpinterleaveHiGroupedUint32x16, "uint", 32, 16, 16, 16, "amd64", "<i32 2, i32 18, i32 3, i32 19, i32 6, i32 22, i32 7, i32 23, i32 10, i32 26, i32 11, i32 27, i32 14, i32 30, i32 15, i32 31>"},
		{ssaop.OpinterleaveHiGroupedUint64x4, "uint", 64, 4, 4, 4, "amd64", "<i32 1, i32 5, i32 3, i32 7>"},
		{ssaop.OpinterleaveHiGroupedUint64x8, "uint", 64, 8, 8, 8, "amd64", "<i32 1, i32 9, i32 3, i32 11, i32 5, i32 13, i32 7, i32 15>"},
		{ssaop.OpInterleaveLoInt16x8, "int", 16, 8, 8, 8, "amd64,arm64", "<i32 0, i32 8, i32 1, i32 9, i32 2, i32 10, i32 3, i32 11>"},
		{ssaop.OpInterleaveLoInt32x4, "int", 32, 4, 4, 4, "amd64,arm64", "<i32 0, i32 4, i32 1, i32 5>"},
		{ssaop.OpInterleaveLoInt64x2, "int", 64, 2, 2, 2, "amd64,arm64", "<i32 0, i32 2>"},
		{ssaop.OpInterleaveLoUint16x8, "uint", 16, 8, 8, 8, "amd64,arm64", "<i32 0, i32 8, i32 1, i32 9, i32 2, i32 10, i32 3, i32 11>"},
		{ssaop.OpInterleaveLoUint32x4, "uint", 32, 4, 4, 4, "amd64,arm64", "<i32 0, i32 4, i32 1, i32 5>"},
		{ssaop.OpInterleaveLoUint64x2, "uint", 64, 2, 2, 2, "amd64,arm64", "<i32 0, i32 2>"},
		{ssaop.OpinterleaveLoGroupedInt16x16, "int", 16, 16, 16, 16, "amd64", "<i32 0, i32 16, i32 1, i32 17, i32 2, i32 18, i32 3, i32 19, i32 8, i32 24, i32 9, i32 25, i32 10, i32 26, i32 11, i32 27>"},
		{ssaop.OpinterleaveLoGroupedInt16x32, "int", 16, 32, 32, 32, "amd64", "<i32 0, i32 32, i32 1, i32 33, i32 2, i32 34, i32 3, i32 35, i32 8, i32 40, i32 9, i32 41, i32 10, i32 42, i32 11, i32 43, i32 16, i32 48, i32 17, i32 49, i32 18, i32 50, i32 19, i32 51, i32 24, i32 56, i32 25, i32 57, i32 26, i32 58, i32 27, i32 59>"},
		{ssaop.OpinterleaveLoGroupedInt32x8, "int", 32, 8, 8, 8, "amd64", "<i32 0, i32 8, i32 1, i32 9, i32 4, i32 12, i32 5, i32 13>"},
		{ssaop.OpinterleaveLoGroupedInt32x16, "int", 32, 16, 16, 16, "amd64", "<i32 0, i32 16, i32 1, i32 17, i32 4, i32 20, i32 5, i32 21, i32 8, i32 24, i32 9, i32 25, i32 12, i32 28, i32 13, i32 29>"},
		{ssaop.OpinterleaveLoGroupedInt64x4, "int", 64, 4, 4, 4, "amd64", "<i32 0, i32 4, i32 2, i32 6>"},
		{ssaop.OpinterleaveLoGroupedInt64x8, "int", 64, 8, 8, 8, "amd64", "<i32 0, i32 8, i32 2, i32 10, i32 4, i32 12, i32 6, i32 14>"},
		{ssaop.OpinterleaveLoGroupedUint16x16, "uint", 16, 16, 16, 16, "amd64", "<i32 0, i32 16, i32 1, i32 17, i32 2, i32 18, i32 3, i32 19, i32 8, i32 24, i32 9, i32 25, i32 10, i32 26, i32 11, i32 27>"},
		{ssaop.OpinterleaveLoGroupedUint16x32, "uint", 16, 32, 32, 32, "amd64", "<i32 0, i32 32, i32 1, i32 33, i32 2, i32 34, i32 3, i32 35, i32 8, i32 40, i32 9, i32 41, i32 10, i32 42, i32 11, i32 43, i32 16, i32 48, i32 17, i32 49, i32 18, i32 50, i32 19, i32 51, i32 24, i32 56, i32 25, i32 57, i32 26, i32 58, i32 27, i32 59>"},
		{ssaop.OpinterleaveLoGroupedUint32x8, "uint", 32, 8, 8, 8, "amd64", "<i32 0, i32 8, i32 1, i32 9, i32 4, i32 12, i32 5, i32 13>"},
		{ssaop.OpinterleaveLoGroupedUint32x16, "uint", 32, 16, 16, 16, "amd64", "<i32 0, i32 16, i32 1, i32 17, i32 4, i32 20, i32 5, i32 21, i32 8, i32 24, i32 9, i32 25, i32 12, i32 28, i32 13, i32 29>"},
		{ssaop.OpinterleaveLoGroupedUint64x4, "uint", 64, 4, 4, 4, "amd64", "<i32 0, i32 4, i32 2, i32 6>"},
		{ssaop.OpinterleaveLoGroupedUint64x8, "uint", 64, 8, 8, 8, "amd64", "<i32 0, i32 8, i32 2, i32 10, i32 4, i32 12, i32 6, i32 14>"},
		{ssaop.OpSetHiFloat32x8, "float", 32, 8, 4, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 8, i32 9, i32 10, i32 11>"},
		{ssaop.OpSetHiFloat32x16, "float", 32, 16, 8, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23>"},
		{ssaop.OpSetHiFloat64x4, "float", 64, 4, 2, 4, "amd64", "<i32 0, i32 1, i32 4, i32 5>"},
		{ssaop.OpSetHiFloat64x8, "float", 64, 8, 4, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 8, i32 9, i32 10, i32 11>"},
		{ssaop.OpSetHiInt8x32, "int", 8, 32, 16, 32, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15, i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47>"},
		{ssaop.OpSetHiInt8x64, "int", 8, 64, 32, 64, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31, i32 64, i32 65, i32 66, i32 67, i32 68, i32 69, i32 70, i32 71, i32 72, i32 73, i32 74, i32 75, i32 76, i32 77, i32 78, i32 79, i32 80, i32 81, i32 82, i32 83, i32 84, i32 85, i32 86, i32 87, i32 88, i32 89, i32 90, i32 91, i32 92, i32 93, i32 94, i32 95>"},
		{ssaop.OpSetHiInt16x16, "int", 16, 16, 8, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23>"},
		{ssaop.OpSetHiInt16x32, "int", 16, 32, 16, 32, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15, i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47>"},
		{ssaop.OpSetHiInt32x8, "int", 32, 8, 4, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 8, i32 9, i32 10, i32 11>"},
		{ssaop.OpSetHiInt32x16, "int", 32, 16, 8, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23>"},
		{ssaop.OpSetHiInt64x4, "int", 64, 4, 2, 4, "amd64", "<i32 0, i32 1, i32 4, i32 5>"},
		{ssaop.OpSetHiInt64x8, "int", 64, 8, 4, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 8, i32 9, i32 10, i32 11>"},
		{ssaop.OpSetHiUint8x32, "uint", 8, 32, 16, 32, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15, i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47>"},
		{ssaop.OpSetHiUint8x64, "uint", 8, 64, 32, 64, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31, i32 64, i32 65, i32 66, i32 67, i32 68, i32 69, i32 70, i32 71, i32 72, i32 73, i32 74, i32 75, i32 76, i32 77, i32 78, i32 79, i32 80, i32 81, i32 82, i32 83, i32 84, i32 85, i32 86, i32 87, i32 88, i32 89, i32 90, i32 91, i32 92, i32 93, i32 94, i32 95>"},
		{ssaop.OpSetHiUint16x16, "uint", 16, 16, 8, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23>"},
		{ssaop.OpSetHiUint16x32, "uint", 16, 32, 16, 32, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15, i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47>"},
		{ssaop.OpSetHiUint32x8, "uint", 32, 8, 4, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 8, i32 9, i32 10, i32 11>"},
		{ssaop.OpSetHiUint32x16, "uint", 32, 16, 8, 16, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 4, i32 5, i32 6, i32 7, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23>"},
		{ssaop.OpSetHiUint64x4, "uint", 64, 4, 2, 4, "amd64", "<i32 0, i32 1, i32 4, i32 5>"},
		{ssaop.OpSetHiUint64x8, "uint", 64, 8, 4, 8, "amd64", "<i32 0, i32 1, i32 2, i32 3, i32 8, i32 9, i32 10, i32 11>"},
		{ssaop.OpSetLoFloat32x8, "float", 32, 8, 4, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpSetLoFloat32x16, "float", 32, 16, 8, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpSetLoFloat64x4, "float", 64, 4, 2, 4, "amd64", "<i32 4, i32 5, i32 2, i32 3>"},
		{ssaop.OpSetLoFloat64x8, "float", 64, 8, 4, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpSetLoInt8x32, "int", 8, 32, 16, 32, "amd64", "<i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpSetLoInt8x64, "int", 8, 64, 32, 64, "amd64", "<i32 64, i32 65, i32 66, i32 67, i32 68, i32 69, i32 70, i32 71, i32 72, i32 73, i32 74, i32 75, i32 76, i32 77, i32 78, i32 79, i32 80, i32 81, i32 82, i32 83, i32 84, i32 85, i32 86, i32 87, i32 88, i32 89, i32 90, i32 91, i32 92, i32 93, i32 94, i32 95, i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47, i32 48, i32 49, i32 50, i32 51, i32 52, i32 53, i32 54, i32 55, i32 56, i32 57, i32 58, i32 59, i32 60, i32 61, i32 62, i32 63>"},
		{ssaop.OpSetLoInt16x16, "int", 16, 16, 8, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpSetLoInt16x32, "int", 16, 32, 16, 32, "amd64", "<i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpSetLoInt32x8, "int", 32, 8, 4, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpSetLoInt32x16, "int", 32, 16, 8, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpSetLoInt64x4, "int", 64, 4, 2, 4, "amd64", "<i32 4, i32 5, i32 2, i32 3>"},
		{ssaop.OpSetLoInt64x8, "int", 64, 8, 4, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpSetLoUint8x32, "uint", 8, 32, 16, 32, "amd64", "<i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpSetLoUint8x64, "uint", 8, 64, 32, 64, "amd64", "<i32 64, i32 65, i32 66, i32 67, i32 68, i32 69, i32 70, i32 71, i32 72, i32 73, i32 74, i32 75, i32 76, i32 77, i32 78, i32 79, i32 80, i32 81, i32 82, i32 83, i32 84, i32 85, i32 86, i32 87, i32 88, i32 89, i32 90, i32 91, i32 92, i32 93, i32 94, i32 95, i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47, i32 48, i32 49, i32 50, i32 51, i32 52, i32 53, i32 54, i32 55, i32 56, i32 57, i32 58, i32 59, i32 60, i32 61, i32 62, i32 63>"},
		{ssaop.OpSetLoUint16x16, "uint", 16, 16, 8, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpSetLoUint16x32, "uint", 16, 32, 16, 32, "amd64", "<i32 32, i32 33, i32 34, i32 35, i32 36, i32 37, i32 38, i32 39, i32 40, i32 41, i32 42, i32 43, i32 44, i32 45, i32 46, i32 47, i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 24, i32 25, i32 26, i32 27, i32 28, i32 29, i32 30, i32 31>"},
		{ssaop.OpSetLoUint32x8, "uint", 32, 8, 4, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpSetLoUint32x16, "uint", 32, 16, 8, 16, "amd64", "<i32 16, i32 17, i32 18, i32 19, i32 20, i32 21, i32 22, i32 23, i32 8, i32 9, i32 10, i32 11, i32 12, i32 13, i32 14, i32 15>"},
		{ssaop.OpSetLoUint64x4, "uint", 64, 4, 2, 4, "amd64", "<i32 4, i32 5, i32 2, i32 3>"},
		{ssaop.OpSetLoUint64x8, "uint", 64, 8, 4, 8, "amd64", "<i32 8, i32 9, i32 10, i32 11, i32 4, i32 5, i32 6, i32 7>"},
		{ssaop.OpConcatEvenInt8x16, "int", 8, 16, 16, 16, "arm64", "<i32 0, i32 2, i32 4, i32 6, i32 8, i32 10, i32 12, i32 14, i32 16, i32 18, i32 20, i32 22, i32 24, i32 26, i32 28, i32 30>"},
		{ssaop.OpConcatEvenInt16x8, "int", 16, 8, 8, 8, "arm64", "<i32 0, i32 2, i32 4, i32 6, i32 8, i32 10, i32 12, i32 14>"},
		{ssaop.OpConcatEvenInt32x4, "int", 32, 4, 4, 4, "arm64", "<i32 0, i32 2, i32 4, i32 6>"},
		{ssaop.OpConcatEvenInt64x2, "int", 64, 2, 2, 2, "arm64", "<i32 0, i32 2>"},
		{ssaop.OpConcatEvenUint8x16, "uint", 8, 16, 16, 16, "arm64", "<i32 0, i32 2, i32 4, i32 6, i32 8, i32 10, i32 12, i32 14, i32 16, i32 18, i32 20, i32 22, i32 24, i32 26, i32 28, i32 30>"},
		{ssaop.OpConcatEvenUint16x8, "uint", 16, 8, 8, 8, "arm64", "<i32 0, i32 2, i32 4, i32 6, i32 8, i32 10, i32 12, i32 14>"},
		{ssaop.OpConcatEvenUint32x4, "uint", 32, 4, 4, 4, "arm64", "<i32 0, i32 2, i32 4, i32 6>"},
		{ssaop.OpConcatEvenUint64x2, "uint", 64, 2, 2, 2, "arm64", "<i32 0, i32 2>"},
		{ssaop.OpConcatOddInt8x16, "int", 8, 16, 16, 16, "arm64", "<i32 1, i32 3, i32 5, i32 7, i32 9, i32 11, i32 13, i32 15, i32 17, i32 19, i32 21, i32 23, i32 25, i32 27, i32 29, i32 31>"},
		{ssaop.OpConcatOddInt16x8, "int", 16, 8, 8, 8, "arm64", "<i32 1, i32 3, i32 5, i32 7, i32 9, i32 11, i32 13, i32 15>"},
		{ssaop.OpConcatOddInt32x4, "int", 32, 4, 4, 4, "arm64", "<i32 1, i32 3, i32 5, i32 7>"},
		{ssaop.OpConcatOddInt64x2, "int", 64, 2, 2, 2, "arm64", "<i32 1, i32 3>"},
		{ssaop.OpConcatOddUint8x16, "uint", 8, 16, 16, 16, "arm64", "<i32 1, i32 3, i32 5, i32 7, i32 9, i32 11, i32 13, i32 15, i32 17, i32 19, i32 21, i32 23, i32 25, i32 27, i32 29, i32 31>"},
		{ssaop.OpConcatOddUint16x8, "uint", 16, 8, 8, 8, "arm64", "<i32 1, i32 3, i32 5, i32 7, i32 9, i32 11, i32 13, i32 15>"},
		{ssaop.OpConcatOddUint32x4, "uint", 32, 4, 4, 4, "arm64", "<i32 1, i32 3, i32 5, i32 7>"},
		{ssaop.OpConcatOddUint64x2, "uint", 64, 2, 2, 2, "arm64", "<i32 1, i32 3>"},
		{ssaop.OpInterleaveEvenInt8x16, "int", 8, 16, 16, 16, "arm64", "<i32 0, i32 16, i32 2, i32 18, i32 4, i32 20, i32 6, i32 22, i32 8, i32 24, i32 10, i32 26, i32 12, i32 28, i32 14, i32 30>"},
		{ssaop.OpInterleaveEvenInt16x8, "int", 16, 8, 8, 8, "arm64", "<i32 0, i32 8, i32 2, i32 10, i32 4, i32 12, i32 6, i32 14>"},
		{ssaop.OpInterleaveEvenInt32x4, "int", 32, 4, 4, 4, "arm64", "<i32 0, i32 4, i32 2, i32 6>"},
		{ssaop.OpInterleaveEvenInt64x2, "int", 64, 2, 2, 2, "arm64", "<i32 0, i32 2>"},
		{ssaop.OpInterleaveEvenUint8x16, "uint", 8, 16, 16, 16, "arm64", "<i32 0, i32 16, i32 2, i32 18, i32 4, i32 20, i32 6, i32 22, i32 8, i32 24, i32 10, i32 26, i32 12, i32 28, i32 14, i32 30>"},
		{ssaop.OpInterleaveEvenUint16x8, "uint", 16, 8, 8, 8, "arm64", "<i32 0, i32 8, i32 2, i32 10, i32 4, i32 12, i32 6, i32 14>"},
		{ssaop.OpInterleaveEvenUint32x4, "uint", 32, 4, 4, 4, "arm64", "<i32 0, i32 4, i32 2, i32 6>"},
		{ssaop.OpInterleaveEvenUint64x2, "uint", 64, 2, 2, 2, "arm64", "<i32 0, i32 2>"},
		{ssaop.OpInterleaveHiInt8x16, "int", 8, 16, 16, 16, "arm64", "<i32 8, i32 24, i32 9, i32 25, i32 10, i32 26, i32 11, i32 27, i32 12, i32 28, i32 13, i32 29, i32 14, i32 30, i32 15, i32 31>"},
		{ssaop.OpInterleaveHiUint8x16, "uint", 8, 16, 16, 16, "arm64", "<i32 8, i32 24, i32 9, i32 25, i32 10, i32 26, i32 11, i32 27, i32 12, i32 28, i32 13, i32 29, i32 14, i32 30, i32 15, i32 31>"},
		{ssaop.OpInterleaveLoInt8x16, "int", 8, 16, 16, 16, "arm64", "<i32 0, i32 16, i32 1, i32 17, i32 2, i32 18, i32 3, i32 19, i32 4, i32 20, i32 5, i32 21, i32 6, i32 22, i32 7, i32 23>"},
		{ssaop.OpInterleaveLoUint8x16, "uint", 8, 16, 16, 16, "arm64", "<i32 0, i32 16, i32 1, i32 17, i32 2, i32 18, i32 3, i32 19, i32 4, i32 20, i32 5, i32 21, i32 6, i32 22, i32 7, i32 23>"},
		{ssaop.OpInterleaveOddInt8x16, "int", 8, 16, 16, 16, "arm64", "<i32 1, i32 17, i32 3, i32 19, i32 5, i32 21, i32 7, i32 23, i32 9, i32 25, i32 11, i32 27, i32 13, i32 29, i32 15, i32 31>"},
		{ssaop.OpInterleaveOddInt16x8, "int", 16, 8, 8, 8, "arm64", "<i32 1, i32 9, i32 3, i32 11, i32 5, i32 13, i32 7, i32 15>"},
		{ssaop.OpInterleaveOddInt32x4, "int", 32, 4, 4, 4, "arm64", "<i32 1, i32 5, i32 3, i32 7>"},
		{ssaop.OpInterleaveOddInt64x2, "int", 64, 2, 2, 2, "arm64", "<i32 1, i32 3>"},
		{ssaop.OpInterleaveOddUint8x16, "uint", 8, 16, 16, 16, "arm64", "<i32 1, i32 17, i32 3, i32 19, i32 5, i32 21, i32 7, i32 23, i32 9, i32 25, i32 11, i32 27, i32 13, i32 29, i32 15, i32 31>"},
		{ssaop.OpInterleaveOddUint16x8, "uint", 16, 8, 8, 8, "arm64", "<i32 1, i32 9, i32 3, i32 11, i32 5, i32 13, i32 7, i32 15>"},
		{ssaop.OpInterleaveOddUint32x4, "uint", 32, 4, 4, 4, "arm64", "<i32 1, i32 5, i32 3, i32 7>"},
		{ssaop.OpInterleaveOddUint64x2, "uint", 64, 2, 2, 2, "arm64", "<i32 1, i32 3>"},
		{ssaop.Opbroadcast1To2Float64x2, "float", 64, 2, 0, 2, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To2Int64x2, "int", 64, 2, 0, 2, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To2Uint64x2, "uint", 64, 2, 0, 2, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To4Float32x4, "float", 32, 4, 0, 4, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To4Float64x2, "float", 64, 2, 0, 4, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To4Int32x4, "int", 32, 4, 0, 4, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To4Int64x2, "int", 64, 2, 0, 4, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To4Uint32x4, "uint", 32, 4, 0, 4, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To4Uint64x2, "uint", 64, 2, 0, 4, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To8Float32x4, "float", 32, 4, 0, 8, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To8Float64x2, "float", 64, 2, 0, 8, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To8Int16x8, "int", 16, 8, 0, 8, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To8Int32x4, "int", 32, 4, 0, 8, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To8Int64x2, "int", 64, 2, 0, 8, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To8Uint16x8, "uint", 16, 8, 0, 8, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To8Uint32x4, "uint", 32, 4, 0, 8, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To8Uint64x2, "uint", 64, 2, 0, 8, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To16Float32x4, "float", 32, 4, 0, 16, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To16Int8x16, "int", 8, 16, 0, 16, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To16Int16x8, "int", 16, 8, 0, 16, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To16Int32x4, "int", 32, 4, 0, 16, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To16Uint8x16, "uint", 8, 16, 0, 16, "amd64,arm64", "zeroinitializer"},
		{ssaop.Opbroadcast1To16Uint16x8, "uint", 16, 8, 0, 16, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To16Uint32x4, "uint", 32, 4, 0, 16, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To32Int8x16, "int", 8, 16, 0, 32, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To32Int16x8, "int", 16, 8, 0, 32, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To32Uint8x16, "uint", 8, 16, 0, 32, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To32Uint16x8, "uint", 16, 8, 0, 32, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To64Int8x16, "int", 8, 16, 0, 64, "amd64", "zeroinitializer"},
		{ssaop.Opbroadcast1To64Uint8x16, "uint", 8, 16, 0, 64, "amd64", "zeroinitializer"},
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
					elem := types.Types[kinds[test.kind][test.bits]]
					output := llvmTestSIMDType("shuffle-output", elem, int64(test.resultLanes))
					resultType := getLLVMType(output)
					vector := func(lanes int) *types.Type {
						if carrier {
							return map[int]*types.Type{128: types.TypeVec128, 256: types.TypeVec256, 512: types.TypeVec512}[lanes*test.bits]
						}
						return llvmTestSIMDType("shuffle-vector", elem, int64(lanes))
					}
					output = vector(test.resultLanes)
					inputs := []*types.Type{vector(test.sourceLanes)}
					if test.otherLanes != 0 {
						inputs = append(inputs, vector(test.otherLanes))
					}
					params := make([]llvm.Type, len(inputs))
					for i, input := range inputs {
						params[i] = getLLVMType(input)
					}
					module := GlobalCtxt.NewModule("static-shuffle")
					CurrentModule = module
					builder := GlobalCtxt.NewBuilder()
					defer module.Dispose()
					defer builder.Dispose()
					function := llvm.AddFunction(module, "shuffle", llvm.FunctionType(resultType, params, false))
					builder.SetInsertPointAtEnd(llvm.AddBasicBlock(function, "entry"))
					context := &LLVMFuncContext{
						F:  &Func{Config: &Config{Arch: arch}, Entry: &Block{CPUfeatures: CPUavx | CPUavx2 | CPUavx512}},
						Vs: make(map[ID]llvm.Value), b: builder,
					}
					context.CPUFeatures = llvmPlanCPUFeatures(context.F)
					args := make([]*Value, len(inputs))
					for i, input := range inputs {
						args[i] = &Value{ID: ID(i + 1), Op: ssaop.OpArg, Type: input}
						context.Vs[args[i].ID] = function.Param(i)
					}
					v := &Value{ID: 3, Op: test.op, Type: output, Args: args}
					builder.CreateRet(context.GenLV(v))
					if err := llvm.VerifyModule(module, llvm.ReturnStatusAction); err != nil {
						t.Fatalf("invalid shuffle IR: %v\n%s", err, module.String())
					}
					ir := module.String()
					// The expected masks are explicit and independent of the lowering's index arithmetic.
					if !strings.Contains(ir, "shufflevector") || !strings.Contains(ir, test.mask) {
						t.Errorf("missing expected lane routing %s\n%s", test.mask, ir)
					}
					if strings.Contains(ir, " undef") || strings.Contains(ir, " poison") {
						t.Errorf("fixed shuffle must not introduce undefined lanes\n%s", ir)
					}
					if strings.Contains(ir, "@llvm.x86.") || strings.Contains(ir, "@llvm.aarch64.") {
						t.Errorf("static routing must use standard vector IR\n%s", ir)
					}
				})
			}
		}
	}
	for op := ssaop.Op(0); int(op) < len(goALLCSIMDOpcodeIndex); op++ {
		info, ok := goALLCSIMDInfo(op)
		if ok && info.lowering >= goALLCSIMDLowerGetLow && info.lowering <= goALLCSIMDLowerInterleaveOdd && !seen[op] {
			t.Errorf("missing static shuffle test for %s", op)
		}
	}
}
