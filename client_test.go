package humanclient

import (
	"bufio"
	"encoding/json"
	"net"
	"testing"
)

// fakeDaemon spins up a one-shot TCP server that reads a single Request line and
// replies with the supplied Response, capturing the request for assertions.
func fakeDaemon(t *testing.T, resp Response, captured *Request) (addr string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		line, err := bufio.NewReader(conn).ReadBytes('\n')
		if err != nil {
			return
		}
		if captured != nil {
			_ = json.Unmarshal(line, captured)
		}
		_ = json.NewEncoder(conn).Encode(resp)
	}()

	return ln.Addr().String()
}

func TestGetTrackerIssues_unmarshal(t *testing.T) {
	payload := []TrackerIssuesResult{{
		TrackerName: "work",
		TrackerRole: "pm",
		Issues:      []Issue{{Key: "SC-1", Title: "hi", StatusType: CategoryStarted}},
	}}
	data, _ := json.Marshal(payload)
	addr := fakeDaemon(t, Response{Stdout: string(data) + "\n"}, nil)

	got, err := GetTrackerIssues(addr, "tok")
	if err != nil {
		t.Fatalf("GetTrackerIssues: %v", err)
	}
	if len(got) != 1 || len(got[0].Issues) != 1 || got[0].Issues[0].Key != "SC-1" {
		t.Fatalf("unexpected result: %+v", got)
	}
	if got[0].Issues[0].StatusType != CategoryStarted {
		t.Fatalf("StatusType not round-tripped: %q", got[0].Issues[0].StatusType)
	}
}

func TestDockerAvailable_true(t *testing.T) {
	addr := fakeDaemon(t, Response{Stdout: "true\n"}, nil)
	got, err := DockerAvailable(addr, "tok")
	if err != nil {
		t.Fatalf("DockerAvailable: %v", err)
	}
	if !got {
		t.Fatalf("expected true")
	}
}

func TestDockerAvailable_false(t *testing.T) {
	addr := fakeDaemon(t, Response{Stdout: "false\n"}, nil)
	got, err := DockerAvailable(addr, "tok")
	if err != nil {
		t.Fatalf("DockerAvailable: %v", err)
	}
	if got {
		t.Fatalf("expected false")
	}
}

func TestBoardTransition_marshalsRequest(t *testing.T) {
	var captured Request
	addr := fakeDaemon(t, Response{Stdout: "\n"}, &captured)

	err := BoardTransition(addr, "tok", BoardTransitionRequest{PMKey: "SC-1", To: BoardImplementation})
	if err != nil {
		t.Fatalf("BoardTransition: %v", err)
	}
	if len(captured.Args) != 2 || captured.Args[0] != "board-transition" {
		t.Fatalf("unexpected args: %+v", captured.Args)
	}
	var req BoardTransitionRequest
	if err := json.Unmarshal([]byte(captured.Args[1]), &req); err != nil {
		t.Fatalf("arg not JSON: %v", err)
	}
	if req.PMKey != "SC-1" || req.To != BoardImplementation {
		t.Fatalf("request not round-tripped: %+v", req)
	}
}
