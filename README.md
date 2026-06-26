# human-daemon-client

The public contract for talking to the `human` daemon: a TCP+JSON client plus
the shared wire-protocol types. It contains **no** tracker, forge, or
daemon-internal logic — only the client surface and the DTOs that cross the
wire, so any consumer (the in-repo desktop GUI today, the TUI tomorrow) depends
on this module rather than on `github.com/gethuman-sh/human/internal/*`.

## What it exports

- **Client calls**: `RunRemoteCapture`, `GetLogMode`/`SetLogMode`,
  `GetNetworkEvents`, `GetTrackerIssues`, `BoardTransition`, `DockerAvailable`,
  `GetPendingConfirms`, `SendConfirmDecision`, `Subscribe`.
- **Discovery helpers**: `ReadInfo`, `InfoPath`, `ReadAlivePid`, `PidPath`,
  `IsProcessAlive`, and the `DefaultPort`/`DefaultChromePort`/`DefaultProxyPort`/
  `DockerHost` constants.
- **Wire types**: `TrackerIssuesResult`, `Issue`, `Category` (+consts),
  `BoardCard`, `BoardStage`/`BoardState` (+consts), `BoardTransitionRequest`,
  `SubscribeEvent`, `PendingConfirm`, `NetworkEvent`, `Request`, `Response`,
  `DaemonInfo`, `ProjectInfo`.

The core `github.com/gethuman-sh/human` module imports this contract and aliases
its own daemon identifiers to these types, so the contract is the single source
of truth for the wire format and the daemon serializes exactly these structs.

## Matched-set versioning

The daemon, GUI, and TUI ship together. This module is **not** independently
versioned and carries **no** versioned wire protocol — the core repo pins it by
pseudo-version and bumps that pin in lockstep with any wire change.

## Local dev flow (go.work)

To build the daemon + in-repo GUI against an un-pushed local checkout of this
module, clone it as a sibling of the core repo and create a git-ignored
`go.work` override:

```sh
# directory layout
#   ./human                 (core repo)
#   ./human-daemon-client   (this repo)

cd human
make dev-workspace   # idempotently runs: go work init . ../human-daemon-client
make desktop         # builds the GUI against the sibling working tree
```

`go.work` is git-ignored, so CI never sees it and resolves the pinned
pseudo-version from the module proxy instead. When you finish a contract change,
push this repo and re-pin from core:

```sh
cd human
go get github.com/gethuman-sh/human-daemon-client@<commit-sha>
```

Commit the contract change and the core pin bump together (matched set).
