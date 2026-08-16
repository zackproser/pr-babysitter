package github

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

func (c *Client) SummarizeReviews(ctx context.Context, repository string, number int) (ReviewSummary, error) {
	result := ReviewSummary{Repository: repository, Number: number}
	out, err := c.runner.Run(ctx, "gh", "pr", "view", strconv.Itoa(number), "-R", repository, "--json", "latestReviews")
	if err != nil {
		return result, fmt.Errorf("loading reviews: %w", err)
	}
	var response struct {
		Reviews []struct {
			Author struct {
				Login string `json:"login"`
			} `json:"author"`
			State string `json:"state"`
			Body  string `json:"body"`
		} `json:"latestReviews"`
	}
	if err := json.Unmarshal(out, &response); err != nil {
		return result, fmt.Errorf("decoding reviews: %w", err)
	}
	for _, review := range response.Reviews {
		body := strings.TrimSpace(review.Body)
		if len(body) > 600 {
			body = body[:600] + "…"
		}
		result.Decisions = append(result.Decisions, ReviewDecision{Author: review.Author.Login, State: review.State, Body: body})
	}
	return result, nil
}
