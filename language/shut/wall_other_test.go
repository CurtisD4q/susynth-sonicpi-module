//go:build !linux || !(amd64 || arm64)

package shut

func behindTheWall(string, string) {}
