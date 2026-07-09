//go:build !windows

package service

import "fmt"

// PrintServiceStatus is a no-op off Windows.
func PrintServiceStatus() error {
	fmt.Println("Service status is only available on Windows.")
	return nil
}
