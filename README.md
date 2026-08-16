# pr-babysitter

`pr-babysitter` turns the pull requests that need your attention into a small,
ranked queue. It is both a command-line program and an MCP server, so the same
GitHub view can be used by humans, `pt`, Crush, or any other MCP client.

It deliberately shells out to the authenticated GitHub CLI. No GitHub token is
stored by this project and no second authentication system is introduced.

## What works in the first slice

- Find open PRs you authored, were assigned, or were asked to review.
- Enrich each PR with checks, review state, mergeability, age, and blocking hints.
- Rank failed checks, conflicts, requested changes, and aging reviews first.
- Re-run failed GitHub Actions jobs, optionally only when names or failed logs
  match configured flaky patterns.
- Expose `pr_dashboard`, `rerun_failed`, and `summarize_reviews` over MCP stdio.
- Emit machine-readable JSON for lightweight integrations.

## Install and try it on macOS

Prerequisites are Go 1.25+ and an authenticated `gh` CLI.

```sh
make install
pr-babysitter --health
pr-babysitter dashboard | jq
```

The default dashboard searches all repositories visible to your authenticated
GitHub user. To scope it, write a generated config file like this:

```json
{
  "github_user": "zackproser",
  "repos": ["workos/*", "zackproser/*"],
  "max_prs": 30,
  "flaky_patterns": ["Timeout", "ECONNRESET", "429"]
}
```

Then run:

```sh
pr-babysitter --config ~/.config/pt/state/pr-babysitter.json dashboard
```

With no subcommand, `pr-babysitter` reserves stdout for MCP JSON-RPC and logs
only to stderr:

```json
{
  "mcp": {
    "pr-babysitter": {
      "type": "stdio",
      "command": "pr-babysitter",
      "args": ["--config", "~/.config/pt/state/pr-babysitter.json"]
    }
  }
}
```

## Safety rails

`rerun_failed` only targets failed runs attached to the PR head SHA. In flaky-only
mode, it requires a configured pattern to match the workflow name, run title, or
failed logs. A caller must opt into a mutation; merely running the dashboard never
changes GitHub state.

## Development

```sh
make test
make lint
make build
```

Every push to `main` is tested, assigned the next conventional semantic version,
tagged, and released with GoReleaser. `feat:` commits bump minor, a conventional
breaking marker bumps major, and everything else bumps patch.

## Why this exists

General-purpose GitHub dashboards optimize for completeness. This project
optimizes for closure: what is blocked, what is aging, and what single action can
move a PR forward now. It is the first standalone extension in the `pt` series.

MIT © 2026 Zachary Proser
