---
name: pr-babysitter
description: Rank pull requests needing attention, inspect checks and reviews, and safely rerun failed GitHub Actions jobs using the authenticated gh CLI.
user-invocable: true
---

# PR Babysitter

Use `pr_dashboard` before making changes to understand which pull request is the
highest-leverage action. Prefer read-only inspection. Call `rerun_failed` only
when the user asks to rerun checks or when an explicitly enabled automation policy
permits it. Keep `only_flaky` true unless the user specifically requests all failed
runs. Use `summarize_reviews` to turn current review decisions into a short action
list, and always identify the repository and PR number in the response.
