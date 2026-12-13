package main

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
)

// reviewListItem is one open pull request in the document of znd review list --json.
type reviewListItem struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
	Files     int    `json:"files"`
}

// reviewList is the document of znd review list --json: the open pull requests of one repo, oldest first.
type reviewList struct {
	PRs    []reviewListItem `json:"prs"`
	Source reviewSource     `json:"source"`
}

const ghListFields = "number,title,createdAt,changedFiles"

// reviewListDoc reads gh pr list for one repo and sorts by creation time, oldest first (run B47). The date is
// created, not updated, so a pull request that was pushed to again keeps its place.
func reviewListDoc(env reviewEnv, repo string) (reviewList, error) {
	doc := reviewList{PRs: []reviewListItem{}}
	raw, err := env.Gh(repo, "pr", "list", "--state", "open", "--limit", "50", "--json", ghListFields)
	if err != nil {
		return doc, err
	}
	var rows []struct {
		Number       int    `json:"number"`
		Title        string `json:"title"`
		CreatedAt    string `json:"createdAt"`
		ChangedFiles int    `json:"changedFiles"`
	}
	if err := json.Unmarshal(raw, &rows); err != nil {
		return doc, errors.New("gh output did not parse: " + strings.SplitN(err.Error(), "\n", 2)[0])
	}
	for _, r := range rows {
		doc.PRs = append(doc.PRs, reviewListItem{Number: r.Number, Title: r.Title, CreatedAt: r.CreatedAt, Files: r.ChangedFiles})
	}
	sort.SliceStable(doc.PRs, func(i, j int) bool {
		if doc.PRs[i].CreatedAt != doc.PRs[j].CreatedAt {
			return doc.PRs[i].CreatedAt < doc.PRs[j].CreatedAt
		}
		return doc.PRs[i].Number < doc.PRs[j].Number
	})
	now := env.Now()
	doc.Source = reviewSource{Via: "gh", ReadAt: now.UTC().Format(time.RFC3339)}
	return doc, nil
}
