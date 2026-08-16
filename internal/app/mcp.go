package app

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	gh "github.com/zackproser/pr-babysitter/internal/github"
)

type DashboardInput struct{}
type DashboardOutput struct {
	Dashboard gh.Dashboard `json:"dashboard"`
}

type RerunInput struct {
	Repository string `json:"repository" jsonschema:"owner/repository containing the pull request"`
	Number     int    `json:"number" jsonschema:"pull request number"`
	OnlyFlaky  bool   `json:"only_flaky,omitempty" jsonschema:"only rerun failures matching configured flaky patterns"`
}
type RerunOutput struct {
	Result gh.RerunResult `json:"result"`
}

type ReviewsInput struct {
	Repository string `json:"repository" jsonschema:"owner/repository containing the pull request"`
	Number     int    `json:"number" jsonschema:"pull request number"`
}
type ReviewsOutput struct {
	Summary gh.ReviewSummary `json:"summary"`
}

func RunMCP(ctx context.Context, client *gh.Client, version string) error {
	server := mcp.NewServer(&mcp.Implementation{Name: "pr-babysitter", Version: version}, nil)
	mcp.AddTool(server, &mcp.Tool{Name: "pr_dashboard", Description: "Return a ranked dashboard of pull requests needing attention."}, func(ctx context.Context, _ *mcp.CallToolRequest, _ DashboardInput) (*mcp.CallToolResult, DashboardOutput, error) {
		dashboard, err := client.Dashboard(ctx)
		return nil, DashboardOutput{Dashboard: dashboard}, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "rerun_failed", Description: "Rerun failed GitHub Actions jobs for a pull request head SHA."}, func(ctx context.Context, _ *mcp.CallToolRequest, input RerunInput) (*mcp.CallToolResult, RerunOutput, error) {
		result, err := client.RerunFailed(ctx, input.Repository, input.Number, input.OnlyFlaky)
		return nil, RerunOutput{Result: result}, err
	})
	mcp.AddTool(server, &mcp.Tool{Name: "summarize_reviews", Description: "Return the latest review decisions and concise review bodies for a pull request."}, func(ctx context.Context, _ *mcp.CallToolRequest, input ReviewsInput) (*mcp.CallToolResult, ReviewsOutput, error) {
		summary, err := client.SummarizeReviews(ctx, input.Repository, input.Number)
		return nil, ReviewsOutput{Summary: summary}, err
	})
	return server.Run(ctx, &mcp.StdioTransport{})
}
