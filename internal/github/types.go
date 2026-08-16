package github

import "time"

type Role string

const (
	RoleOwned           Role = "owned"
	RoleAssigned        Role = "assigned"
	RoleReviewRequested Role = "review_requested"
)

type State string

const (
	StateChecksFailed     State = "checks_failed"
	StateConflict         State = "conflict"
	StateChangesRequested State = "changes_requested"
	StateChecksPending    State = "checks_pending"
	StateReviewNeeded     State = "review_needed"
	StateDraft            State = "draft"
	StateReady            State = "ready"
	StateWaitingReview    State = "waiting_review"
	StateUnknown          State = "unknown"
)

type CheckSummary struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Pending int `json:"pending"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

type PullRequest struct {
	Repository         string       `json:"repository"`
	Number             int          `json:"number"`
	Title              string       `json:"title"`
	URL                string       `json:"url"`
	Role               Role         `json:"role"`
	State              State        `json:"state"`
	Reason             string       `json:"reason"`
	Priority           int          `json:"priority"`
	IsDraft            bool         `json:"is_draft"`
	Mergeable          string       `json:"mergeable"`
	MergeState         string       `json:"merge_state"`
	ReviewDecision     string       `json:"review_decision"`
	HeadRefName        string       `json:"head_ref_name"`
	HeadRefOID         string       `json:"head_ref_oid"`
	BlockingOthers     bool         `json:"blocking_others"`
	Checks             CheckSummary `json:"checks"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
	AgeHours           int          `json:"age_hours"`
	NeedsYourAttention bool         `json:"needs_your_attention"`
}

type Dashboard struct {
	GeneratedAt  time.Time     `json:"generated_at"`
	PullRequests []PullRequest `json:"pull_requests"`
	Warnings     []string      `json:"warnings,omitempty"`
}

type RerunResult struct {
	Repository string  `json:"repository"`
	Number     int     `json:"number"`
	RunIDs     []int64 `json:"run_ids"`
	SkippedIDs []int64 `json:"skipped_ids,omitempty"`
}

type ReviewDecision struct {
	Author string `json:"author"`
	State  string `json:"state"`
	Body   string `json:"body,omitempty"`
}

type ReviewSummary struct {
	Repository string           `json:"repository"`
	Number     int              `json:"number"`
	Decisions  []ReviewDecision `json:"decisions"`
}
