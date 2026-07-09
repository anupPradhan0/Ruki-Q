//go:build !windows

package service

// InstallRoot is set on Windows install only.
var InstallRoot string

func ResolveInstallRoot() (string, error) {
	return "", nil
}
