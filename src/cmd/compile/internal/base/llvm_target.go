// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package base

// LLVMTargetTriple reports the GoObj target for a supported LLVM backend.
// Other cross-compilation targets use the native backend by default.
func LLVMTargetTriple(goos, goarch string) string {
	switch goos + "/" + goarch {
	case "darwin/arm64":
		return "aarch64-apple-darwin-goobj"
	case "linux/arm64":
		return "aarch64-unknown-linux-goobj"
	case "linux/amd64":
		return "x86_64-unknown-linux-goobj"
	case "windows/amd64":
		return "x86_64-pc-windows-goobj"
	}
	return ""
}
