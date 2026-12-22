// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"cmd/compile/internal/ssa/ssaop"
)

type goALLCSIMDLowering uint8

const (
	goALLCSIMDLowerNone goALLCSIMDLowering = iota
	goALLCSIMDLowerAdd
	goALLCSIMDLowerSub
	goALLCSIMDLowerAddSaturated
	goALLCSIMDLowerSubSaturated
	goALLCSIMDLowerExtractElement
	goALLCSIMDLowerInsertElement
	goALLCSIMDLowerReduceAdd
	goALLCSIMDLowerReduceMax
	goALLCSIMDLowerReduceMin
	goALLCSIMDLowerMul
	goALLCSIMDLowerDiv
	goALLCSIMDLowerAnd
	goALLCSIMDLowerOr
	goALLCSIMDLowerXor
	goALLCSIMDLowerAndNot
	goALLCSIMDLowerOrNot
	goALLCSIMDLowerNot
	goALLCSIMDLowerNeg
	goALLCSIMDLowerAbs
	goALLCSIMDLowerSqrt
	goALLCSIMDLowerScale
	goALLCSIMDLowerReciprocal
	goALLCSIMDLowerReciprocalSqrt
	goALLCSIMDLowerRoundEven
	goALLCSIMDLowerFloor
	goALLCSIMDLowerCeil
	goALLCSIMDLowerTrunc
	goALLCSIMDLowerRoundScaled
	goALLCSIMDLowerFloorScaled
	goALLCSIMDLowerCeilScaled
	goALLCSIMDLowerTruncScaled
	goALLCSIMDLowerRoundScaledResidue
	goALLCSIMDLowerFloorScaledResidue
	goALLCSIMDLowerCeilScaledResidue
	goALLCSIMDLowerTruncScaledResidue
	goALLCSIMDLowerBitSelect
	goALLCSIMDLowerBitSelectNot
	goALLCSIMDLowerBlendBytes
	goALLCSIMDLowerBlendMasked
	goALLCSIMDLowerCompress
	goALLCSIMDLowerExpand
	goALLCSIMDLowerBroadcastLowMasked
	goALLCSIMDLowerTernary
	goALLCSIMDLowerOnesCount
	goALLCSIMDLowerLeadingZeros
	goALLCSIMDLowerMax
	goALLCSIMDLowerMin
	goALLCSIMDLowerEqual
	goALLCSIMDLowerNotEqual
	goALLCSIMDLowerGreater
	goALLCSIMDLowerGreaterEqual
	goALLCSIMDLowerLess
	goALLCSIMDLowerLessEqual
	goALLCSIMDLowerAverage
	goALLCSIMDLowerLeadingSignBits
	goALLCSIMDLowerMulHigh
	goALLCSIMDLowerMulWidenEven
	goALLCSIMDLowerMulWidenLow
	goALLCSIMDLowerCarrylessMulWidenLow
	goALLCSIMDLowerCarrylessMul
	goALLCSIMDLowerAESEncrypt
	goALLCSIMDLowerAESEncryptLast
	goALLCSIMDLowerAESDecrypt
	goALLCSIMDLowerAESDecryptLast
	goALLCSIMDLowerAESKeygen
	goALLCSIMDLowerAESInverseMix
	goALLCSIMDLowerGFMul
	goALLCSIMDLowerGFAffine
	goALLCSIMDLowerGFAffineInverse
	goALLCSIMDLowerSHA1Rounds
	goALLCSIMDLowerSHA1NextE
	goALLCSIMDLowerSHA1Message1
	goALLCSIMDLowerSHA1Message2
	goALLCSIMDLowerSHA256Rounds
	goALLCSIMDLowerSHA256Message1
	goALLCSIMDLowerSHA256Message2
	goALLCSIMDLowerMulSign
	goALLCSIMDLowerMulAddInteger
	goALLCSIMDLowerFMA
	goALLCSIMDLowerFMAAddEven
	goALLCSIMDLowerFMAAddOdd
	goALLCSIMDLowerPairMin
	goALLCSIMDLowerPairMax
	goALLCSIMDLowerPairAdd
	goALLCSIMDLowerDotPairs
	goALLCSIMDLowerRotateLeft
	goALLCSIMDLowerRotateRight
	goALLCSIMDLowerFunnelLeft
	goALLCSIMDLowerFunnelRight
	goALLCSIMDLowerFunnelAllLeft
	goALLCSIMDLowerFunnelAllRight
	goALLCSIMDLowerDotPairsUSSat
	goALLCSIMDLowerSum8AbsDiff
	goALLCSIMDLowerPairSub
	goALLCSIMDLowerPairAdd128
	goALLCSIMDLowerPairSub128
	goALLCSIMDLowerPairSAddSat
	goALLCSIMDLowerPairSSubSat
	goALLCSIMDLowerPairSAddSat128
	goALLCSIMDLowerPairSSubSat128
	goALLCSIMDLowerAddOddSubEven
	goALLCSIMDLowerExtendInteger
	goALLCSIMDLowerTruncateInteger
	goALLCSIMDLowerSaturateInteger
	goALLCSIMDLowerSaturateIntegerPack128
	goALLCSIMDLowerConvertFloat
	goALLCSIMDLowerMaskedSaturate
	goALLCSIMDLowerMaskedTrunc
	goALLCSIMDLowerMinPosUnsigned
	goALLCSIMDLowerEnlarge
	goALLCSIMDLowerGetLow
	goALLCSIMDLowerGetHigh
	goALLCSIMDLowerSetLow
	goALLCSIMDLowerSetHigh
	goALLCSIMDLowerBroadcastLow
	goALLCSIMDLowerInterleaveLow
	goALLCSIMDLowerInterleaveHigh
	goALLCSIMDLowerInterleaveLow128
	goALLCSIMDLowerInterleaveHigh128
	goALLCSIMDLowerConcatEven
	goALLCSIMDLowerConcatOdd
	goALLCSIMDLowerInterleaveEven
	goALLCSIMDLowerInterleaveOdd
	goALLCSIMDLowerPermute
	goALLCSIMDLowerConcatPermute
	goALLCSIMDLowerLookupOrZero
	goALLCSIMDLowerPermuteOrZero
	goALLCSIMDLowerPermuteOrZero128
	goALLCSIMDLowerPermute32_128
	goALLCSIMDLowerPermuteLow16_128
	goALLCSIMDLowerPermuteHigh16_128
	goALLCSIMDLowerConcatSelect128
	goALLCSIMDLowerConcatPermute128
	goALLCSIMDLowerConcatShiftBytes128
	goALLCSIMDLowerShiftAllLeft
	goALLCSIMDLowerShiftAllRight
	goALLCSIMDLowerShiftLeft
	goALLCSIMDLowerShiftRight
	goALLCSIMDLowerShiftSignedCount
	goALLCSIMDLowerShiftSignedCountSaturated
)

type goALLCSIMDLane uint8

const (
	goALLCSIMDLaneInvalid goALLCSIMDLane = iota
	goALLCSIMDLaneInt
	goALLCSIMDLaneUint
	goALLCSIMDLaneFloat
)

// goALLCSIMDArchInfo contains only architecture-specific lowering decisions.
// Source instruction shapes are validated by simdgen instead of being copied
// into the compiler's generated tables.
type goALLCSIMDArchInfo struct {
	cpuProfile   string
	operandOrder string
}

type goALLCSIMDOpInfo struct {
	lowering       goALLCSIMDLowering
	lane           goALLCSIMDLane
	laneBits       uint8
	resultLaneBits uint8          // conversions only; TypeVec retains width, not lane shape
	resultLane     goALLCSIMDLane // invalid means the same kind as lane
	amd64          goALLCSIMDArchInfo
	arm64          goALLCSIMDArchInfo
}

func goALLCSIMDInfo(op ssaop.Op) (goALLCSIMDOpInfo, bool) {
	switch op {
	case ssaop.OpTruncFloat64x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerTrunc, lane: goALLCSIMDLaneFloat, laneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpTruncFloat32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerTrunc, lane: goALLCSIMDLaneFloat, laneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpRoundFloat64x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerRoundEven, lane: goALLCSIMDLaneFloat, laneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpRoundFloat32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerRoundEven, lane: goALLCSIMDLaneFloat, laneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpFloorFloat64x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerFloor, lane: goALLCSIMDLaneFloat, laneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpFloorFloat32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerFloor, lane: goALLCSIMDLaneFloat, laneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToUint64Uint8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 8, resultLane: goALLCSIMDLaneUint, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToUint64Uint8x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 8, resultLane: goALLCSIMDLaneUint, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpExtendToUint64Uint32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 32, resultLane: goALLCSIMDLaneUint, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToUint64Uint16x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 16, resultLane: goALLCSIMDLaneUint, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToUint64Uint16x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 16, resultLane: goALLCSIMDLaneUint, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpExtendToUint32Uint8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 8, resultLane: goALLCSIMDLaneUint, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToUint32Uint8x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 8, resultLane: goALLCSIMDLaneUint, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpExtendToUint32Uint16x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 16, resultLane: goALLCSIMDLaneUint, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToUint16Uint8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneUint, laneBits: 8, resultLane: goALLCSIMDLaneUint, resultLaneBits: 16, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToInt64Int8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 8, resultLane: goALLCSIMDLaneInt, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToInt64Int8x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 8, resultLane: goALLCSIMDLaneInt, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpExtendToInt64Int32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 32, resultLane: goALLCSIMDLaneInt, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToInt64Int16x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 16, resultLane: goALLCSIMDLaneInt, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToInt64Int16x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 16, resultLane: goALLCSIMDLaneInt, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpExtendToInt32Int8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 8, resultLane: goALLCSIMDLaneInt, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToInt32Int8x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 8, resultLane: goALLCSIMDLaneInt, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpExtendToInt32Int16x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 16, resultLane: goALLCSIMDLaneInt, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpExtendToInt16Int8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerExtendInteger, lane: goALLCSIMDLaneInt, laneBits: 8, resultLane: goALLCSIMDLaneInt, resultLaneBits: 16, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpConvertToUint64Float32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerConvertFloat, lane: goALLCSIMDLaneFloat, laneBits: 32, resultLane: goALLCSIMDLaneUint, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpConvertToInt64Float32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerConvertFloat, lane: goALLCSIMDLaneFloat, laneBits: 32, resultLane: goALLCSIMDLaneInt, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpConvertToFloat64Uint32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerConvertFloat, lane: goALLCSIMDLaneUint, laneBits: 32, resultLane: goALLCSIMDLaneFloat, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpConvertToFloat64Int32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerConvertFloat, lane: goALLCSIMDLaneInt, laneBits: 32, resultLane: goALLCSIMDLaneFloat, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpConvertToFloat64Float32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerConvertFloat, lane: goALLCSIMDLaneFloat, laneBits: 32, resultLane: goALLCSIMDLaneFloat, resultLaneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpCeilFloat64x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerCeil, lane: goALLCSIMDLaneFloat, laneBits: 64, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpCeilFloat32x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerCeil, lane: goALLCSIMDLaneFloat, laneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OptruncToUint32MaskedUint64x2, ssaop.OptruncToUint32MaskedUint64x4:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedTrunc, lane: goALLCSIMDLaneUint, laneBits: 64, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpsaturateToUint32MaskedUint64x2, ssaop.OpsaturateToUint32MaskedUint64x4:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedSaturate, lane: goALLCSIMDLaneUint, laneBits: 64, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OptruncToUint16MaskedUint32x4, ssaop.OptruncToUint16MaskedUint32x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedTrunc, lane: goALLCSIMDLaneUint, laneBits: 32, resultLaneBits: 16, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpsaturateToUint16MaskedUint32x4, ssaop.OpsaturateToUint16MaskedUint32x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedSaturate, lane: goALLCSIMDLaneUint, laneBits: 32, resultLaneBits: 16, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OptruncToUint8MaskedUint16x8, ssaop.OptruncToUint8MaskedUint16x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedTrunc, lane: goALLCSIMDLaneUint, laneBits: 16, resultLaneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpsaturateToUint8MaskedUint16x8, ssaop.OpsaturateToUint8MaskedUint16x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedSaturate, lane: goALLCSIMDLaneUint, laneBits: 16, resultLaneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpsaturateToInt32MaskedInt64x2, ssaop.OpsaturateToInt32MaskedInt64x4:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedSaturate, lane: goALLCSIMDLaneInt, laneBits: 64, resultLaneBits: 32, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpsaturateToInt16MaskedInt32x4, ssaop.OpsaturateToInt16MaskedInt32x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedSaturate, lane: goALLCSIMDLaneInt, laneBits: 32, resultLaneBits: 16, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpsaturateToInt8MaskedInt16x8, ssaop.OpsaturateToInt8MaskedInt16x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMaskedSaturate, lane: goALLCSIMDLaneInt, laneBits: 16, resultLaneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpinterleaveLoGroupedUint8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerInterleaveLow128, lane: goALLCSIMDLaneUint, laneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpinterleaveHiGroupedUint8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerInterleaveHigh128, lane: goALLCSIMDLaneUint, laneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpinterleaveLoGroupedUint8x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerInterleaveLow128, lane: goALLCSIMDLaneUint, laneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpinterleaveHiGroupedUint8x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerInterleaveHigh128, lane: goALLCSIMDLaneUint, laneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpinterleaveLoGroupedInt8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerInterleaveLow128, lane: goALLCSIMDLaneInt, laneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpinterleaveHiGroupedInt8x64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerInterleaveHigh128, lane: goALLCSIMDLaneInt, laneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx512"}}, true
	case ssaop.OpinterleaveLoGroupedInt8x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerInterleaveLow128, lane: goALLCSIMDLaneInt, laneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpinterleaveHiGroupedInt8x32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerInterleaveHigh128, lane: goALLCSIMDLaneInt, laneBits: 8, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpconcatSaturateToUint8GroupedInt16x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerSaturateIntegerPack128, lane: goALLCSIMDLaneInt, laneBits: 16, resultLaneBits: 8, resultLane: goALLCSIMDLaneUint, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpconcatSaturateToUint8Int16x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerSaturateIntegerPack128, lane: goALLCSIMDLaneInt, laneBits: 16, resultLaneBits: 8, resultLane: goALLCSIMDLaneUint, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx"}}, true
	case ssaop.OpconcatSaturateToInt8GroupedInt16x16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerSaturateIntegerPack128, lane: goALLCSIMDLaneInt, laneBits: 16, resultLaneBits: 8, resultLane: goALLCSIMDLaneInt, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx2"}}, true
	case ssaop.OpconcatSaturateToInt8Int16x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerSaturateIntegerPack128, lane: goALLCSIMDLaneInt, laneBits: 16, resultLaneBits: 8, resultLane: goALLCSIMDLaneInt, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx"}}, true
	case ssaop.OpminPosUnsignedUint16x8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerMinPosUnsigned, lane: goALLCSIMDLaneUint, laneBits: 16, amd64: goALLCSIMDArchInfo{cpuProfile: "x86.avx"}}, true
	case ssaop.OpIfElse8, ssaop.OpMasked8:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerBlendMasked, lane: goALLCSIMDLaneUint, laneBits: 8}, true
	case ssaop.OpIfElse16, ssaop.OpMasked16:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerBlendMasked, lane: goALLCSIMDLaneUint, laneBits: 16}, true
	case ssaop.OpIfElse32, ssaop.OpMasked32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerBlendMasked, lane: goALLCSIMDLaneUint, laneBits: 32}, true
	case ssaop.OpIfElse64, ssaop.OpMasked64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerBlendMasked, lane: goALLCSIMDLaneUint, laneBits: 64}, true
	case ssaop.OpIfElseFloat32, ssaop.OpMaskedFloat32:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerBlendMasked, lane: goALLCSIMDLaneUint, laneBits: 32}, true
	case ssaop.OpIfElseFloat64, ssaop.OpMaskedFloat64:
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerBlendMasked, lane: goALLCSIMDLaneUint, laneBits: 64}, true
	}
	if op == ssaop.OpcarrylessMultiplyWidenLoUint8x16 {
		return goALLCSIMDOpInfo{lowering: goALLCSIMDLowerCarrylessMulWidenLow, lane: goALLCSIMDLaneUint, laneBits: 8}, true
	}
	if op < 0 || int(op) >= len(goALLCSIMDOpcodeIndex) {
		return goALLCSIMDOpInfo{}, false
	}
	index := goALLCSIMDOpcodeIndex[op]
	if index == 0 {
		return goALLCSIMDOpInfo{}, false
	}
	return goALLCSIMDOpTable[index], true
}

func (info goALLCSIMDOpInfo) archInfo(arch string) goALLCSIMDArchInfo {
	switch arch {
	case "amd64":
		return info.amd64
	case "arm64":
		return info.arm64
	default:
		return goALLCSIMDArchInfo{}
	}
}
