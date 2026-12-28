//go:build linux && (amd64 || arm64)

package shut

import (
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/unix"
)

// A second wall, round the first. What runs a set is the sandbox, and it is the
// sandbox that keeps the set from the computer. Should that ever have a hole, what
// comes out of it is in a program with the rights of whoever plays. So the program
// gives those up, as soon as it has read all it will ever need, and before it has
// seen a set: from then on Linux itself refuses it every call but those listed
// here, with "operation not permitted", on every thread and for as long as it runs.
// It cannot take that back. It has its input and its output, which are open, its
// memory and its clock.

// allowed are the calls that Go needs to go on running with no more than that. A
// Go that needs another is refused it, and the tests show it: they ask the
// language everything with this wall up.
var allowed = []uint32{
	// what is open already
	unix.SYS_READ, unix.SYS_WRITE, unix.SYS_CLOSE,
	// memory
	unix.SYS_MMAP, unix.SYS_MUNMAP, unix.SYS_MPROTECT, unix.SYS_MADVISE, unix.SYS_MINCORE, unix.SYS_BRK,
	// threads: that they are threads is looked at apart (clone)
	unix.SYS_FUTEX, unix.SYS_EXIT, unix.SYS_EXIT_GROUP, unix.SYS_GETTID, unix.SYS_GETPID, unix.SYS_SCHED_YIELD, unix.SYS_SCHED_GETAFFINITY,
	unix.SYS_SET_ROBUST_LIST, unix.SYS_RSEQ, unix.SYS_MEMBARRIER,
	// signals, which Go stops its own threads with: tgkill is looked at apart
	unix.SYS_RT_SIGACTION, unix.SYS_RT_SIGPROCMASK, unix.SYS_RT_SIGRETURN, unix.SYS_SIGALTSTACK, unix.SYS_RESTART_SYSCALL,
	// time, and waiting
	unix.SYS_CLOCK_GETTIME, unix.SYS_GETTIMEOFDAY, unix.SYS_NANOSLEEP, unix.SYS_CLOCK_NANOSLEEP,
	unix.SYS_EPOLL_CREATE1, unix.SYS_EPOLL_CTL, unix.SYS_EPOLL_PWAIT, unix.SYS_EVENTFD2,
	unix.SYS_GETRANDOM,
}

// giveUp puts the wall up. An error is a system that has no such thing, or will
// not have it here: the sandbox is as it was.
func giveUp() error {
	arch, ok := map[string]uint32{"amd64": unix.AUDIT_ARCH_X86_64, "arm64": unix.AUDIT_ARCH_AARCH64}[runtime.GOARCH]
	if !ok {
		return unix.ENOTSUP
	}
	const (
		load   = unix.BPF_LD | unix.BPF_W | unix.BPF_ABS
		is     = unix.BPF_JMP | unix.BPF_JEQ | unix.BPF_K
		has    = unix.BPF_JMP | unix.BPF_JSET | unix.BPF_K
		give   = unix.BPF_RET | unix.BPF_K
		number = 0  // where seccomp_data has the call's number, the kind of
		kind   = 4  // processor it is made for,
		first  = 16 // and the lower half of its first argument
		second = 24 // and of its second
	)
	var (
		yes = unix.SockFilter{Code: give, K: unix.SECCOMP_RET_ALLOW}
		no  = unix.SockFilter{Code: give, K: unix.SECCOMP_RET_ERRNO | uint32(unix.EPERM)}
	)
	filter := []unix.SockFilter{
		// a call made as another processor's has other numbers
		{Code: load, K: kind}, {Code: is, K: arch, Jt: 1}, no,
		{Code: load, K: number},
		// clone, for a thread of this program and not for another program
		{Code: is, K: unix.SYS_CLONE, Jf: 4}, {Code: load, K: first}, {Code: has, K: unix.CLONE_THREAD, Jf: 1}, yes, no,
		// clone3 keeps what it is asked for where it cannot be looked at. It is not
		// there, says this, and then clone is used
		{Code: is, K: unix.SYS_CLONE3, Jf: 1}, {Code: give, K: unix.SECCOMP_RET_ERRNO | uint32(unix.ENOSYS)},
		// prctl, for the names Go gives its memory
		{Code: is, K: unix.SYS_PRCTL, Jf: 4}, {Code: load, K: first}, {Code: is, K: unix.PR_SET_VMA, Jf: 1}, yes, no,
		// tgkill, for the threads of this process
		{Code: is, K: unix.SYS_TGKILL, Jf: 4}, {Code: load, K: first}, {Code: is, K: uint32(unix.Getpid()), Jf: 1}, yes, no,
		// fcntl, for the flags of what is open, which is all that Go asks of it
		{Code: is, K: unix.SYS_FCNTL, Jf: 7}, {Code: load, K: second},
		{Code: is, K: unix.F_GETFL, Jt: 3}, {Code: is, K: unix.F_SETFL, Jt: 2}, {Code: is, K: unix.F_GETFD, Jt: 1}, {Code: is, K: unix.F_SETFD, Jf: 1}, yes, no,
	}
	for _, call := range allowed {
		filter = append(filter, unix.SockFilter{Code: is, K: call, Jf: 1}, yes)
	}
	filter = append(filter, no)

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	// without this only an administrator's program may
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return err
	}
	prog := unix.SockFprog{Len: uint16(len(filter)), Filter: &filter[0]}
	// on every thread there is, or on none
	other, _, errno := unix.Syscall(unix.SYS_SECCOMP, unix.SECCOMP_SET_MODE_FILTER, unix.SECCOMP_FILTER_FLAG_TSYNC, uintptr(unsafe.Pointer(&prog)))
	runtime.KeepAlive(filter)
	switch {
	case errno != 0:
		return errno
	case other != 0:
		return fmt.Errorf("thread %d would not", other)
	}
	return nil
}
