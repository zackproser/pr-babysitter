package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

type OSRunner struct{}

func (OSRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("%s failed: %w: %s", name, err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

type Config struct {
	GitHubUser    string   `json:"github_user"`
	Repos         []string `json:"repos"`
	MaxPRs        int      `json:"max_prs"`
	FlakyPatterns []string `json:"flaky_patterns"`
}

func (c Config) withDefaults() Config {
	if c.GitHubUser == "" {
		c.GitHubUser = "@me"
	}
	if c.MaxPRs <= 0 {
		c.MaxPRs = 30
	}
	return c
}

type Client struct {
	runner Runner
	config Config
	now    func() time.Time
}

func NewClient(runner Runner, cfg Config) *Client {
	return &Client{runner: runner, config: cfg.withDefaults(), now: time.Now}
}

type searchRepository struct {
	NameWithOwner string `json:"nameWithOwner"`
}

type searchPR struct {
	Repository searchRepository `json:"repository"`
	Number     int              `json:"number"`
	Title      string           `json:"title"`
	URL        string           `json:"url"`
	CreatedAt  time.Time        `json:"createdAt"`
	UpdatedAt  time.Time        `json:"updatedAt"`
	IsDraft    bool             `json:"isDraft"`
}

type detailPR struct {
	Body              string     `json:"body"`
	IsDraft           bool       `json:"isDraft"`
	MergeStateStatus  string     `json:"mergeStateStatus"`
	Mergeable         string     `json:"mergeable"`
	ReviewDecision    string     `json:"reviewDecision"`
	HeadRefName       string     `json:"headRefName"`
	HeadRefOID        string     `json:"headRefOid"`
	StatusCheckRollup []rawCheck `json:"statusCheckRollup"`
}

type rawCheck struct {
	Type       string `json:"__typename"`
	Name       string `json:"name"`
	Context    string `json:"context"`
	Status     string `json:"status"`
	State      string `json:"state"`
	Conclusion string `json:"conclusion"`
}

type candidate struct {
	Search searchPR
	Role   Role
}

func (c *Client) Dashboard(ctx context.Context) (Dashboard, error) {
	candidates := make(map[string]candidate)
	warnings := make([]string, 0)
	queries := []struct {
		flag string
		role Role
	}{
		{"--author", RoleOwned},
		{"--review-requested", RoleReviewRequested},
		{"--assignee", RoleAssigned},
	}

	for _, query := range queries {
		prs, err := c.search(ctx, query.flag)
		if err != nil {
			warnings = append(warnings, err.Error())
			continue
		}
		for _, pr := range prs {
			existing, ok := candidates[pr.URL]
			if !ok || roleWeight(query.role) > roleWeight(existing.Role) {
				candidates[pr.URL] = candidate{Search: pr, Role: query.role}
			}
		}
	}

	if len(candidates) == 0 && len(warnings) == len(queries) {
		return Dashboard{}, errors.New(strings.Join(warnings, "; "))
	}

	items := make([]candidate, 0, len(candidates))
	for _, item := range candidates {
		items = append(items, item)
	}
	slices.SortFunc(items, func(a, b candidate) int { return strings.Compare(a.Search.URL, b.Search.URL) })

	prs := make([]PullRequest, len(items))
	var warningMu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i := range items {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			pr, err := c.enrich(ctx, items[index])
			if err != nil {
				pr = c.partial(items[index])
				warningMu.Lock()
				warnings = append(warnings, err.Error())
				warningMu.Unlock()
			}
			prs[index] = pr
		}(i)
	}
	wg.Wait()

	sort.SliceStable(prs, func(i, j int) bool {
		if prs[i].Priority == prs[j].Priority {
			return prs[i].UpdatedAt.Before(prs[j].UpdatedAt)
		}
		return prs[i].Priority > prs[j].Priority
	})
	return Dashboard{GeneratedAt: c.now().UTC(), PullRequests: prs, Warnings: warnings}, nil
}

func roleWeight(role Role) int {
	switch role {
	case RoleOwned:
		return 3
	case RoleReviewRequested:
		return 2
	case RoleAssigned:
		return 1
	default:
		return 0
	}
}

func (c *Client) search(ctx context.Context, filter string) ([]searchPR, error) {
	args := []string{"search", "prs", filter, c.config.GitHubUser, "--state", "open", "--sort", "updated", "--order", "desc", "--limit", strconv.Itoa(c.config.MaxPRs), "--json", "number,title,url,repository,createdAt,updatedAt,isDraft"}
	for _, scope := range c.config.Repos {
		owner, repo, ok := strings.Cut(scope, "/")
		if !ok || owner == "" || repo == "" {
			continue
		}
		if repo == "*" {
			args = append(args, "--owner", owner)
		} else {
			args = append(args, "--repo", scope)
		}
	}
	out, err := c.runner.Run(ctx, "gh", args...)
	if err != nil {
		return nil, fmt.Errorf("searching PRs (%s): %w", filter, err)
	}
	var prs []searchPR
	if err := json.Unmarshal(out, &prs); err != nil {
		return nil, fmt.Errorf("decoding PR search: %w", err)
	}
	return prs, nil
}

func (c *Client) enrich(ctx context.Context, item candidate) (PullRequest, error) {
	out, err := c.runner.Run(ctx, "gh", "pr", "view", item.Search.URL, "--json", "body,isDraft,mergeStateStatus,mergeable,reviewDecision,headRefName,headRefOid,statusCheckRollup")
	if err != nil {
		return PullRequest{}, fmt.Errorf("loading %s: %w", item.Search.URL, err)
	}
	var detail detailPR
	if err := json.Unmarshal(out, &detail); err != nil {
		return PullRequest{}, fmt.Errorf("decoding %s: %w", item.Search.URL, err)
	}
	pr := c.partial(item)
	pr.IsDraft = detail.IsDraft
	pr.MergeState = detail.MergeStateStatus
	pr.Mergeable = detail.Mergeable
	pr.ReviewDecision = detail.ReviewDecision
	pr.HeadRefName = detail.HeadRefName
	pr.HeadRefOID = detail.HeadRefOID
	pr.BlockingOthers = bodySignalsBlocking(detail.Body)
	pr.Checks = summarizeChecks(detail.StatusCheckRollup)
	pr.State, pr.Reason, pr.Priority = rank(pr)
	pr.NeedsYourAttention = pr.Priority >= 700
	return pr, nil
}

func (c *Client) partial(item candidate) PullRequest {
	now := c.now()
	pr := PullRequest{
		Repository: item.Search.Repository.NameWithOwner,
		Number:     item.Search.Number,
		Title:      item.Search.Title,
		URL:        item.Search.URL,
		Role:       item.Role,
		State:      StateUnknown,
		Reason:     "GitHub details unavailable",
		Priority:   400,
		IsDraft:    item.Search.IsDraft,
		CreatedAt:  item.Search.CreatedAt,
		UpdatedAt:  item.Search.UpdatedAt,
		AgeHours:   int(now.Sub(item.Search.CreatedAt).Hours()),
	}
	return pr
}

var blockingPattern = regexp.MustCompile(`(?i)\b(blocks|blocking)\b[^\n]{0,80}(#\d+|https://github\.com/)`)

func bodySignalsBlocking(body string) bool {
	return blockingPattern.MatchString(body)
}

func summarizeChecks(checks []rawCheck) CheckSummary {
	var summary CheckSummary
	for _, check := range checks {
		summary.Total++
		status := strings.ToUpper(check.Status)
		state := strings.ToUpper(check.State)
		conclusion := strings.ToUpper(check.Conclusion)
		switch {
		case status != "" && status != "COMPLETED":
			summary.Pending++
		case state == "PENDING":
			summary.Pending++
		case conclusion == "FAILURE" || conclusion == "TIMED_OUT" || conclusion == "STARTUP_FAILURE" || conclusion == "ACTION_REQUIRED" || state == "FAILURE" || state == "ERROR":
			summary.Failed++
		case conclusion == "SKIPPED" || conclusion == "NEUTRAL" || conclusion == "CANCELLED" || state == "EXPECTED":
			summary.Skipped++
		default:
			summary.Passed++
		}
	}
	return summary
}

func rank(pr PullRequest) (State, string, int) {
	ageBoost := min(pr.AgeHours/12, 99)
	switch {
	case pr.IsDraft:
		return StateDraft, "Draft; no action expected yet", 300
	case pr.Checks.Failed > 0:
		return StateChecksFailed, fmt.Sprintf("%d check(s) failed", pr.Checks.Failed), 1000 + ageBoost
	case strings.EqualFold(pr.Mergeable, "CONFLICTING") || strings.EqualFold(pr.MergeState, "DIRTY"):
		return StateConflict, "Merge conflict", 950 + ageBoost
	case strings.EqualFold(pr.ReviewDecision, "CHANGES_REQUESTED"):
		return StateChangesRequested, "Changes requested", 900 + ageBoost
	case pr.Checks.Pending > 0:
		return StateChecksPending, fmt.Sprintf("%d check(s) still running", pr.Checks.Pending), 800 + ageBoost
	case pr.Role == RoleReviewRequested:
		return StateReviewNeeded, "Your review is requested", 750 + ageBoost
	case pr.BlockingOthers:
		return StateReady, "Marked as blocking other work", 720 + ageBoost
	case strings.EqualFold(pr.MergeState, "CLEAN") && pr.Checks.Failed == 0:
		return StateReady, "Ready to move toward merge", 650 + ageBoost
	case pr.Role == RoleOwned:
		return StateWaitingReview, "Waiting on review or merge requirements", 550 + ageBoost
	default:
		return StateUnknown, "Needs triage", 450 + ageBoost
	}
}
