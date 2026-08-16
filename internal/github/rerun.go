package github

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type run struct {
	DatabaseID   int64  `json:"databaseId"`
	Conclusion   string `json:"conclusion"`
	Name         string `json:"name"`
	WorkflowName string `json:"workflowName"`
	DisplayTitle string `json:"displayTitle"`
	HeadSHA      string `json:"headSha"`
}

func (c *Client) RerunFailed(ctx context.Context, repository string, number int, onlyFlaky bool) (RerunResult, error) {
	result := RerunResult{Repository: repository, Number: number}
	out, err := c.runner.Run(ctx, "gh", "pr", "view", strconv.Itoa(number), "-R", repository, "--json", "headRefOid")
	if err != nil {
		return result, fmt.Errorf("loading PR head: %w", err)
	}
	var head struct {
		OID string `json:"headRefOid"`
	}
	if err := json.Unmarshal(out, &head); err != nil || head.OID == "" {
		return result, fmt.Errorf("decoding PR head: %w", err)
	}

	out, err = c.runner.Run(ctx, "gh", "run", "list", "-R", repository, "--commit", head.OID, "--status", "failure", "--limit", "30", "--json", "databaseId,conclusion,name,workflowName,displayTitle,headSha")
	if err != nil {
		return result, fmt.Errorf("listing failed runs: %w", err)
	}
	var runs []run
	if err := json.Unmarshal(out, &runs); err != nil {
		return result, fmt.Errorf("decoding failed runs: %w", err)
	}

	for _, candidate := range runs {
		matched := !onlyFlaky || c.matchesFlaky(candidate.Name+"\n"+candidate.WorkflowName+"\n"+candidate.DisplayTitle)
		if onlyFlaky && !matched {
			logs, logErr := c.runner.Run(ctx, "gh", "run", "view", strconv.FormatInt(candidate.DatabaseID, 10), "-R", repository, "--log-failed")
			matched = logErr == nil && c.matchesFlaky(string(logs))
		}
		if !matched {
			result.SkippedIDs = append(result.SkippedIDs, candidate.DatabaseID)
			continue
		}
		if _, err := c.runner.Run(ctx, "gh", "run", "rerun", strconv.FormatInt(candidate.DatabaseID, 10), "-R", repository, "--failed"); err != nil {
			return result, fmt.Errorf("rerunning workflow %d: %w", candidate.DatabaseID, err)
		}
		result.RunIDs = append(result.RunIDs, candidate.DatabaseID)
	}
	return result, nil
}

func (c *Client) matchesFlaky(text string) bool {
	text = strings.ToLower(text)
	for _, pattern := range c.config.FlakyPatterns {
		if pattern != "" && strings.Contains(text, strings.ToLower(pattern)) {
			return true
		}
	}
	return false
}
