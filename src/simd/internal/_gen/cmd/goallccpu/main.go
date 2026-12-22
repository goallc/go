// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command goallccpu generates GoALLC's runtime and LLVM feature tables.
package main

import (
	"flag"
	"log"
)

func main() {
	root := flag.String("goroot", "../../../../../..", "destination Go source tree")
	flag.Parse()
	// Preserve the profile names understood by the LLVM plugin. Go 1.28
	// calls the 128-bit carryless multiplication feature AVXCLMUL.
	if err := Generate(*root, map[string][]string{"AVXAES": {"AVX", "AES"}, "AVXPCLMULQDQ": {"AVX", "PCLMULQDQ"}}); err != nil {
		log.Fatal(err)
	}
}
