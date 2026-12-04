//go:build darwin && cgo

package activity

/*
#include <fcntl.h>
#include <stdlib.h>
#include <spawn.h>
#include <sys/types.h>

extern char **environ;
int responsibility_spawnattrs_setdisclaim(posix_spawnattr_t *attrs, int disclaim);

static int dc_spawn_disclaimed(const char *path, int out_fd, pid_t *pid) {
	posix_spawn_file_actions_t actions;
	posix_spawnattr_t attr;
	int rc = posix_spawn_file_actions_init(&actions);
	if (rc != 0) return rc;
	rc = posix_spawnattr_init(&attr);
	if (rc != 0) { posix_spawn_file_actions_destroy(&actions); return rc; }
	if (rc == 0) rc = posix_spawn_file_actions_addopen(&actions, 0, "/dev/null", O_RDONLY, 0);
	if (rc == 0) rc = posix_spawn_file_actions_adddup2(&actions, out_fd, 1);
	if (rc == 0) rc = posix_spawn_file_actions_addopen(&actions, 2, "/dev/null", O_WRONLY, 0);
	// Inherit only the descriptors named above.
	if (rc == 0) rc = posix_spawnattr_setflags(&attr, POSIX_SPAWN_CLOEXEC_DEFAULT);
	if (rc == 0) rc = responsibility_spawnattrs_setdisclaim(&attr, 1);
	if (rc == 0) {
		char *argv[] = {(char *)path, NULL};
		rc = posix_spawn(pid, path, &actions, &attr, argv, environ);
	}
	posix_spawnattr_destroy(&attr);
	posix_spawn_file_actions_destroy(&actions);
	return rc;
}
*/
import "C"

import (
	"os"
	"syscall"
	"unsafe"
)

// spawnHelper starts the helper as its own TCC responsible process, so the
// Input Monitoring grant of DotControlActivity.app applies to it.
func spawnHelper(helper string) (*os.Process, *os.File, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	path := C.CString(helper)
	defer C.free(unsafe.Pointer(path))
	var pid C.pid_t
	rc := C.dc_spawn_disclaimed(path, C.int(w.Fd()), &pid)
	_ = w.Close()
	if rc != 0 {
		_ = r.Close()
		return nil, nil, &os.PathError{Op: "posix_spawn", Path: helper, Err: syscall.Errno(rc)}
	}
	p, err := os.FindProcess(int(pid))
	if err != nil {
		_ = r.Close()
		return nil, nil, err
	}
	return p, r, nil
}
