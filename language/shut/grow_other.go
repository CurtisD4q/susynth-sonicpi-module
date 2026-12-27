//go:build !unix

package shut

import "github.com/tetratelabs/wazero/experimental"

// grower gives memory that grows in place: not on this system.
func grower() experimental.MemoryAllocator { return nil }
