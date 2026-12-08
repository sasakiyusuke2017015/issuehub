// Package version はバイナリの版を持つ。
package version

// Version はバイナリの版。ビルドのときに `-ldflags "-X issuehub/internal/version.Version=<版>"` で入れる。
var Version = "dev"
