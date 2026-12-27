//go:build !linux || !(amd64 || arm64)

package shut

import "errors"

// giveUp is for Linux (wall_linux.go).
func giveUp() error { return errors.ErrUnsupported }
