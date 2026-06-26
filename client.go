package humanclient

import (
	"bufio"
	"encoding/json"
	"net"
	"os"
	"strings"
	"time"
)

const dialTimeout = 5 * time.Second

// RunRemoteCapture connects to the daemon and runs args, returning stdout
// as bytes instead of printing to os.Stdout.
func RunRemoteCapture(addr, token string, args []string) ([]byte, error) {
	conn, err := net.DialTimeout("tcp", addr, dialTimeout)
	if err != nil {
		return nil, WrapWithDetails(err, "cannot reach daemon", "addr", addr)
	}
	defer func() { _ = conn.Close() }()

	cwd, _ := os.Getwd()
	req := Request{
		Token:     token,
		Args:      args,
		ClientPID: os.Getpid(),
		Cwd:       cwd,
	}

	enc := json.NewEncoder(conn)
	if err := enc.Encode(req); err != nil {
		return nil, WrapWithDetails(err, "failed to send request")
	}

	reader := bufio.NewReader(conn)
	line, err := reader.ReadBytes('\n')
	if err != nil {
		return nil, WrapWithDetails(err, "failed to read response")
	}

	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return nil, WrapWithDetails(err, "invalid response from daemon")
	}

	if resp.ExitCode != 0 {
		return nil, WithDetails("daemon command failed", "stderr", resp.Stderr)
	}

	return []byte(resp.Stdout), nil
}

// GetLogMode fetches the current traffic log mode from the daemon.
func GetLogMode(addr, token string) (string, error) {
	out, err := RunRemoteCapture(addr, token, []string{"log-mode"})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// SetLogMode sets the traffic log mode on the daemon. Returns the new mode.
func SetLogMode(addr, token, mode string) (string, error) {
	out, err := RunRemoteCapture(addr, token, []string{"log-mode", mode})
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// GetNetworkEvents fetches the current ambient network activity buffer
// from the daemon. Returns a nil slice (not a nil error) when the daemon
// replies with an empty list so the TUI can collapse the panel.
func GetNetworkEvents(addr, token string) ([]NetworkEvent, error) {
	out, err := RunRemoteCapture(addr, token, []string{"network-events"})
	if err != nil {
		return nil, err
	}
	var events []NetworkEvent
	if err := json.Unmarshal(out, &events); err != nil {
		return nil, WrapWithDetails(err, "invalid network events JSON")
	}
	return events, nil
}

// GetTrackerIssues fetches open issues from all configured tracker projects via the daemon.
func GetTrackerIssues(addr, token string) ([]TrackerIssuesResult, error) {
	out, err := RunRemoteCapture(addr, token, []string{"tracker-issues"})
	if err != nil {
		return nil, err
	}
	var results []TrackerIssuesResult
	if err := json.Unmarshal(out, &results); err != nil {
		return nil, WrapWithDetails(err, "invalid tracker issues JSON")
	}
	return results, nil
}

// BoardTransition asks the daemon to advance a card one pipeline stage. The
// request is sent as a single JSON arg so multi-word PM titles survive arg
// splitting on the daemon side.
func BoardTransition(addr, token string, req BoardTransitionRequest) error {
	data, err := json.Marshal(req)
	if err != nil {
		return WrapWithDetails(err, "marshaling board transition request")
	}
	_, err = RunRemoteCapture(addr, token, []string{"board-transition", string(data)})
	return err
}

// DockerAvailable asks the daemon whether a Docker engine is reachable. The
// daemon holds devcontainer access, so the GUI delegates the probe rather than
// constructing a Docker client itself.
func DockerAvailable(addr, token string) (bool, error) {
	out, err := RunRemoteCapture(addr, token, []string{"docker-available"})
	if err != nil {
		return false, err
	}
	var available bool
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(out))), &available); err != nil {
		return false, WrapWithDetails(err, "invalid docker-available JSON")
	}
	return available, nil
}

// GetPendingConfirms fetches pending destructive operation confirmations from the daemon.
func GetPendingConfirms(addr, token string) ([]PendingConfirm, error) {
	out, err := RunRemoteCapture(addr, token, []string{"pending-confirms"})
	if err != nil {
		return nil, err
	}
	var results []PendingConfirm
	if err := json.Unmarshal(out, &results); err != nil {
		return nil, WrapWithDetails(err, "invalid pending confirms JSON")
	}
	return results, nil
}

// SendConfirmDecision sends a confirmation decision for a pending destructive operation.
func SendConfirmDecision(addr, token, id string, approved bool) error {
	decision := "no"
	if approved {
		decision = "yes"
	}
	_, err := RunRemoteCapture(addr, token, []string{"confirm-op", id, decision})
	return err
}

// Subscribe opens a persistent connection to the daemon's subscribe endpoint.
// It returns a channel that receives a signal each time the daemon's state
// changes, and a cleanup function that closes the connection.
// The channel is closed when the connection drops or cleanup is called.
func Subscribe(addr, token string) (<-chan SubscribeEvent, func(), error) {
	conn, err := net.DialTimeout("tcp", addr, dialTimeout)
	if err != nil {
		return nil, nil, WrapWithDetails(err, "cannot reach daemon", "addr", addr)
	}

	cwd, _ := os.Getwd()
	req := Request{
		Token:     token,
		Args:      []string{"subscribe"},
		ClientPID: os.Getpid(),
		Cwd:       cwd,
	}
	enc := json.NewEncoder(conn)
	if err := enc.Encode(req); err != nil {
		_ = conn.Close()
		return nil, nil, WrapWithDetails(err, "failed to send subscribe request")
	}

	ch := make(chan SubscribeEvent, 1)
	go func() {
		defer close(ch)
		reader := bufio.NewReader(conn)
		for {
			line, readErr := reader.ReadBytes('\n')
			if readErr != nil {
				return
			}
			var evt SubscribeEvent
			if json.Unmarshal(line, &evt) == nil {
				select {
				case ch <- evt:
				default: // coalesce if TUI hasn't consumed yet
				}
			}
		}
	}()

	cleanup := func() { _ = conn.Close() }
	return ch, cleanup, nil
}
