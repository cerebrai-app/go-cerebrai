// Package uvarchive names uv's release archives. It is shared by the uv
// package, which downloads them, and by its generator, internal/uv/gen,
// which records their checksums, so the two can't disagree. The generator
// can't import the uv package, whose release.go it writes.
package uvarchive

import "strings"

// Triples are the platforms brainctl installs uv on, as uv names them in its
// release archives.
var Triples = []string{
	"aarch64-apple-darwin",
	"aarch64-pc-windows-msvc",
	"aarch64-unknown-linux-gnu",
	"aarch64-unknown-linux-musl",
	"x86_64-apple-darwin",
	"x86_64-pc-windows-msvc",
	"x86_64-unknown-linux-gnu",
	"x86_64-unknown-linux-musl",
}

// Name is the name of uv's release archive for triple: a .zip on Windows, a
// .tar.gz elsewhere.
func Name(triple string) string {
	if strings.HasSuffix(triple, "-windows-msvc") {
		return "uv-" + triple + ".zip"
	}
	return "uv-" + triple + ".tar.gz"
}
