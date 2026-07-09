module rukiq/agent

// Directive pinned to 1.20 so the SAME source builds with Go 1.20 for the
// Windows 7 lane (Go 1.21 dropped Win7 support). Newer toolchains still build
// fine with a lower directive. pkg/logger keeps a go1.21 (slog) impl and a
// !go1.21 (Go 1.20) twin, selected automatically by build tag. Do NOT use Go
// 1.21+ language/stdlib features here without gating them, or the Win7 build
// (`make build-windows7`) breaks.
go 1.20

require (
	golang.org/x/sys v0.26.0
	gopkg.in/yaml.v3 v3.0.1
)
