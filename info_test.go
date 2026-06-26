package humanclient

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/spf13/afero"
)

func TestReadInfo_success(t *testing.T) {
	// Swap the package filesystem for an in-memory one seeded with a valid
	// daemon.json at the well-known path.
	orig := fs
	t.Cleanup(func() { fs = orig })
	mem := afero.NewMemMapFs()
	fs = mem

	const body = `{"addr":"127.0.0.1:19285","token":"abc","pid":42}`
	if err := afero.WriteFile(mem, InfoPath(), []byte(body), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}

	info, err := ReadInfo()
	if err != nil {
		t.Fatalf("ReadInfo: %v", err)
	}
	if info.Addr != "127.0.0.1:19285" || info.Token != "abc" || info.PID != 42 {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestIsReachable_dialable(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer func() { _ = ln.Close() }()

	info := DaemonInfo{Addr: ln.Addr().String()}
	if !info.IsReachable() {
		t.Fatalf("expected reachable")
	}
}

func TestIsReachable_unreachable(t *testing.T) {
	if (DaemonInfo{}).IsReachable() {
		t.Fatalf("empty addr should be unreachable")
	}
	// Reserved TEST-NET address that should not accept connections.
	if (DaemonInfo{Addr: "192.0.2.1:1"}).IsReachable() {
		t.Fatalf("expected unreachable")
	}
}

func TestReadAlivePid_self(t *testing.T) {
	// Write the current process PID and assert it reports alive.
	if err := os.WriteFile(PidPath(), []byte(strconv.Itoa(os.Getpid())), 0o600); err != nil {
		t.Fatalf("write pid: %v", err)
	}
	t.Cleanup(func() { _ = os.Remove(PidPath()) })

	pid, alive := ReadAlivePid()
	if !alive || pid != os.Getpid() {
		t.Fatalf("expected self alive, got pid=%d alive=%v", pid, alive)
	}
}

func TestReadAlivePid_absent(t *testing.T) {
	// Ensure no pid file exists.
	_ = os.Remove(PidPath())
	if _, alive := ReadAlivePid(); alive {
		t.Fatalf("expected not alive when pid file absent")
	}
}

func TestInfoPath_underHumanDir(t *testing.T) {
	if filepath.Base(InfoPath()) != "daemon.json" {
		t.Fatalf("unexpected info path: %s", InfoPath())
	}
}
