package github

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeRunner struct {
	responses map[string]string
	calls     []string
	mu        sync.Mutex
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	key := name + " " + strings.Join(args, " ")
	f.mu.Lock()
	f.calls = append(f.calls, key)
	f.mu.Unlock()
	for fragment, response := range f.responses {
		if strings.Contains(key, fragment) {
			return []byte(response), nil
		}
	}
	return nil, fmt.Errorf("unexpected command: %s", key)
}

func TestDashboardRanksFailedOwnedPRAheadOfReview(t *testing.T) {
	searchOwned := `[{"repository":{"nameWithOwner":"zackproser/pt"},"number":7,"title":"Fix focus","url":"https://github.com/zackproser/pt/pull/7","createdAt":"2026-08-14T12:00:00Z","updatedAt":"2026-08-15T12:00:00Z","isDraft":false}]`
	searchReview := `[{"repository":{"nameWithOwner":"workos/docs"},"number":8,"title":"Review docs","url":"https://github.com/workos/docs/pull/8","createdAt":"2026-08-10T12:00:00Z","updatedAt":"2026-08-11T12:00:00Z","isDraft":false}]`
	runner := &fakeRunner{responses: map[string]string{
		"search prs --author":                             searchOwned,
		"search prs --review-requested":                   searchReview,
		"search prs --assignee":                           `[]`,
		"pr view https://github.com/zackproser/pt/pull/7": `{"mergeStateStatus":"BLOCKED","mergeable":"MERGEABLE","headRefName":"fix","headRefOid":"abc","statusCheckRollup":[{"__typename":"CheckRun","name":"test","status":"COMPLETED","conclusion":"FAILURE"}]}`,
		"pr view https://github.com/workos/docs/pull/8":   `{"mergeStateStatus":"CLEAN","mergeable":"MERGEABLE","headRefName":"docs","headRefOid":"def","statusCheckRollup":[{"__typename":"CheckRun","name":"test","status":"COMPLETED","conclusion":"SUCCESS"}]}`,
	}}
	client := NewClient(runner, Config{GitHubUser: "zackproser", Repos: []string{"workos/*", "zackproser/*"}})
	client.now = func() time.Time { return time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC) }
	dashboard, err := client.Dashboard(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(dashboard.PullRequests) != 2 {
		t.Fatalf("got %d PRs", len(dashboard.PullRequests))
	}
	if dashboard.PullRequests[0].State != StateChecksFailed {
		t.Fatalf("first state = %s", dashboard.PullRequests[0].State)
	}
	if dashboard.PullRequests[1].State != StateReviewNeeded {
		t.Fatalf("second state = %s", dashboard.PullRequests[1].State)
	}
}

func TestRerunFailedOnlyRerunsMatchingFlake(t *testing.T) {
	runner := &fakeRunner{responses: map[string]string{
		"pr view 7":    `{"headRefOid":"abc"}`,
		"run list":     `[{"databaseId":42,"conclusion":"failure","name":"CI","workflowName":"tests","displayTitle":"Fix focus","headSha":"abc"},{"databaseId":43,"conclusion":"failure","name":"lint","workflowName":"lint","displayTitle":"Fix focus","headSha":"abc"}]`,
		"run view 42":  "network ECONNRESET while fetching",
		"run view 43":  "deterministic lint error",
		"run rerun 42": "",
	}}
	client := NewClient(runner, Config{FlakyPatterns: []string{"ECONNRESET"}})
	result, err := client.RerunFailed(context.Background(), "zackproser/pt", 7, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.RunIDs) != 1 || result.RunIDs[0] != 42 {
		t.Fatalf("rerun IDs = %v", result.RunIDs)
	}
	if len(result.SkippedIDs) != 1 || result.SkippedIDs[0] != 43 {
		t.Fatalf("skipped IDs = %v", result.SkippedIDs)
	}
}

func TestBodySignalsBlocking(t *testing.T) {
	if !bodySignalsBlocking("This blocks #123 until the migration lands") {
		t.Fatal("expected blocking hint")
	}
	if bodySignalsBlocking("Blocked by #123") {
		t.Fatal("blocked-by text should not claim this PR blocks others")
	}
}

func TestExpectedStatusContextDoesNotStayPending(t *testing.T) {
	summary := summarizeChecks([]rawCheck{{Type: "StatusContext", State: "EXPECTED"}})
	if summary.Pending != 0 || summary.Skipped != 1 {
		t.Fatalf("summary = %#v", summary)
	}
}
