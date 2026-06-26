package humanclient

import "time"

// Category is the provider-agnostic semantic status bucket carried on the wire.
// It mirrors github.com/gethuman-sh/human/internal/tracker.Category; the
// contract defines its own copy so it has zero dependency on the core tracker
// package (which is forge-coupled). Values are identical so JSON round-trips
// between the daemon's tracker.Category and this Category losslessly.
type Category string

const (
	CategoryUnknown   Category = ""          // not populated (e.g. Jira transitions)
	CategoryUnstarted Category = "unstarted" // work not yet begun
	CategoryStarted   Category = "started"   // actively in progress
	CategoryDone      Category = "done"      // completed successfully
	CategoryClosed    Category = "closed"    // finished but not completed (cancelled/removed)
)

// Issue is the wire DTO for a tracker issue. It copies only the JSON-tagged
// fields of github.com/gethuman-sh/human/internal/tracker.Issue — none of its
// methods (e.g. IsBug) or forge dependencies — so the contract stays free of
// any tracker/forge coupling. The daemon maps tracker.Issue → Issue at the
// fetch seam; consumers map back as needed.
type Issue struct {
	Key         string    `json:"key"`
	Project     string    `json:"project"` // project key, e.g. "KAN"
	Type        string    `json:"type"`    // issue type, e.g. "Task", "Bug"
	Title       string    `json:"title"`
	Status      string    `json:"status"`
	StatusType  Category  `json:"status_type,omitempty"` // semantic bucket, see Category
	Priority    string    `json:"priority"`
	Assignee    string    `json:"assignee"`
	Reporter    string    `json:"reporter"`
	Description string    `json:"description"`          // markdown
	URL         string    `json:"url,omitempty"`        // web URL for opening in browser
	UpdatedAt   time.Time `json:"updated_at"`           // last modification timestamp
	ParentKey   string    `json:"parent_key,omitempty"` // parent issue key (subtask support)
	Labels      []string  `json:"labels,omitempty"`     // tags/labels on the issue
}

// BoardStage is one of the five pipeline columns (plus a synthetic "hidden"
// stage for closed PM tickets that never entered the pipeline). The drag-board
// GUI renders cards into these columns; the daemon derives the stage from the
// [human:…] comment markers a PM ticket carries.
type BoardStage string

const (
	BoardBacklog        BoardStage = "backlog"
	BoardPlanning       BoardStage = "planning"
	BoardImplementation BoardStage = "implementation"
	BoardVerification   BoardStage = "verification"
	BoardDoneStage      BoardStage = "done"
	BoardHidden         BoardStage = "hidden"
)

// BoardState is the within-stage status of a card: empty for an idle card
// sitting at the head of a stage, running while an agent works the stage,
// done once the stage's success marker lands, failed on an error marker.
type BoardState string

const (
	BoardIdle    BoardState = ""
	BoardRunning BoardState = "running"
	BoardDone    BoardState = "done"
	BoardFailed  BoardState = "failed"
)

// BoardCard is the derived per-PM placement on the pipeline board. It is the
// single source of truth shared on the wire with the GUI and TUI, so neither
// re-derives from raw comments. The daemon's DeriveBoardCard produces it.
type BoardCard struct {
	Stage          BoardStage `json:"stage"`
	State          BoardState `json:"state"`
	EngineeringKey string     `json:"engineering_key,omitempty"`
	Branch         string     `json:"branch,omitempty"`
	PRURL          string     `json:"pr_url,omitempty"`
	Error          string     `json:"error,omitempty"`
}

// BoardTransitionRequest is the wire request for advancing a card one stage.
// PMTitle is carried from the card so the Done stage can title the PR without a
// second tracker fetch.
type BoardTransitionRequest struct {
	PMKey   string     `json:"pm_key"`
	PMTitle string     `json:"pm_title"`
	From    BoardStage `json:"from"`
	To      BoardStage `json:"to"`
}

// TrackerIssuesResult is the wire type for a single tracker/project's issues.
//
// ReadyForReview carries the engineering ticket keys that a PM tracker has
// currently flagged for review via a [human:ready-for-review] comment. It is
// populated on engineering-tracker results (where the keys actually live) so
// the TUI can join it against Issues without a separate lookup.
type TrackerIssuesResult struct {
	TrackerName    string   `json:"tracker_name"`
	TrackerKind    string   `json:"tracker_kind"`
	TrackerRole    string   `json:"tracker_role,omitempty"`
	Project        string   `json:"project"`
	Issues         []Issue  `json:"issues"`
	ReadyForReview []string `json:"ready_for_review,omitempty"`
	// ReadyForReviewPRs maps an engineering ticket key to the pull-request URL
	// carried on its handoff comment's optional `pr:` line, when present.
	ReadyForReviewPRs map[string]string `json:"ready_for_review_prs,omitempty"`
	// BoardCards is the derived pipeline placement per PM issue key, for the
	// drag-board GUI. It is PM-role-only (maps a PM issue key → its derived
	// BoardCard) and is left nil on engineering-tracker results.
	BoardCards map[string]BoardCard `json:"board_cards,omitempty"`
	Err        string               `json:"error,omitempty"`
}

// Request is sent from the client to the daemon (one JSON line per connection).
type Request struct {
	Version   string            `json:"version"`
	Token     string            `json:"token"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env,omitempty"`
	ClientPID int               `json:"client_pid,omitempty"` // parent PID (Claude process) for connection tracking
	Cwd       string            `json:"cwd,omitempty"`        // client working directory for project routing
}

// Response is sent from the daemon back to the client (one or more JSON lines per connection).
type Response struct {
	Stdout        string `json:"stdout"`
	Stderr        string `json:"stderr"`
	ExitCode      int    `json:"exit_code"`
	AwaitCallback bool   `json:"await_callback,omitempty"`
	Callback      string `json:"callback,omitempty"`
	AwaitConfirm  bool   `json:"await_confirm,omitempty"`  // line 1: daemon paused, awaiting TUI confirmation
	ConfirmID     string `json:"confirm_id,omitempty"`     // unique identifier for the pending operation
	ConfirmPrompt string `json:"confirm_prompt,omitempty"` // human-readable prompt, e.g. "Delete JIRA-123?"
}

// SubscribeEvent is a notification sent over a persistent subscribe connection.
// For "agent-stopped" events, AgentName identifies the agent to remove
// immediately without waiting for the next discovery cycle.
type SubscribeEvent struct {
	Type      string `json:"type"`            // "change", "agent-stopped"
	AgentName string `json:"agent,omitempty"` // set for agent lifecycle events
}

// PendingConfirm is the wire type for a single pending destructive operation
// awaiting user confirmation via the TUI.
type PendingConfirm struct {
	ID        string `json:"id"`
	Operation string `json:"operation"` // "DeleteIssue", "EditIssue"
	Tracker   string `json:"tracker"`   // tracker kind, e.g. "jira", "linear"
	Key       string `json:"key"`       // issue key, e.g. "KAN-1"
	Prompt    string `json:"prompt"`
	CreatedAt string `json:"created_at"`
	ClientPID int    `json:"client_pid"` // PID of the Claude instance that triggered the operation
}

// NetworkEvent is a single ambient network activity row as rendered by the TUI
// activity panel. Consecutive events with the same Host and Source are
// collapsed into one row with an incrementing Count and a refreshed LastSeen
// timestamp.
type NetworkEvent struct {
	Source   string    `json:"source"` // "proxy" | "oauth" | "fail"
	Status   string    `json:"status"` // "forward" | "intercept" | "block" | "no-sni" | "parse-fail" | "dial-fail" | "callback"
	Host     string    `json:"host"`   // may be empty for pre-SNI failures
	Count    int       `json:"count"`  // >=1
	LastSeen time.Time `json:"last_seen"`
}
