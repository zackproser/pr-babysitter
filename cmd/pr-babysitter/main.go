package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/zackproser/pr-babysitter/internal/app"
	gh "github.com/zackproser/pr-babysitter/internal/github"
)

var version = "dev"

func main() {
	os.Exit(run(context.Background(), os.Args[1:]))
}

func run(ctx context.Context, args []string) int {
	flags := flag.NewFlagSet("pr-babysitter", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	configPath := flags.String("config", "", "path to generated JSON config")
	health := flags.Bool("health", false, "check dependencies and exit")
	showVersion := flags.Bool("version", false, "print version and exit")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if *showVersion {
		fmt.Println(version)
		return 0
	}
	runner := gh.OSRunner{}
	if *health {
		if _, err := runner.Run(ctx, "gh", "auth", "status"); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		fmt.Println("ok")
		return 0
	}
	cfg, err := app.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	client := gh.NewClient(runner, cfg)
	rest := flags.Args()
	if len(rest) == 0 || rest[0] == "mcp" {
		if err := app.RunMCP(ctx, client, version); err != nil {
			slog.Error("MCP server stopped", "error", err)
			return 1
		}
		return 0
	}
	switch rest[0] {
	case "dashboard":
		dashboard, err := client.Dashboard(ctx)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return writeJSON(dashboard)
	case "rerun":
		rerunFlags := flag.NewFlagSet("rerun", flag.ContinueOnError)
		repo := rerunFlags.String("repo", "", "owner/repository")
		number := rerunFlags.Int("number", 0, "pull request number")
		onlyFlaky := rerunFlags.Bool("only-flaky", true, "only rerun configured flaky failures")
		if err := rerunFlags.Parse(rest[1:]); err != nil || *repo == "" || *number <= 0 {
			fmt.Fprintln(os.Stderr, "usage: pr-babysitter [--config path] rerun --repo owner/repo --number N [--only-flaky=true]")
			return 2
		}
		result, err := client.RerunFailed(ctx, *repo, *number, *onlyFlaky)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return writeJSON(result)
	case "reviews":
		if len(rest) != 3 {
			fmt.Fprintln(os.Stderr, "usage: pr-babysitter reviews owner/repo number")
			return 2
		}
		number, err := strconv.Atoi(rest[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "invalid pull request number")
			return 2
		}
		summary, err := client.SummarizeReviews(ctx, rest[1], number)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		return writeJSON(summary)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", rest[0])
		return 2
	}
}

func writeJSON(value any) int {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
