//usr/bin/env go run "$0" "$@"; exit $?

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type author struct {
	Login string `json:"login"`
}

type pull struct {
	Number    int      `json:"number"`
	Title     string   `json:"title"`
	State     string   `json:"state"`
	Draft     bool     `json:"draft"`
	Author    author   `json:"author"`
	Labels    []string `json:"labels"`
	CreatedAt string   `json:"created_at"`
	UpdatedAt string   `json:"updated_at"`
	Comments  int      `json:"comments"`
	Head      string   `json:"head"`
	Body      string   `json:"body"`
}

type special struct {
	title     string
	labels    []string
	updatedAt string
}

var specials = map[int]special{
	37:  {"Charge the proration when a plan changes mid-cycle", []string{"billing", "backend"}, "2026-08-14T10:02:11Z"},
	112: {"Retry a declined card once before marking the invoice unpaid", []string{"billing", "api"}, "2026-09-20T15:41:37Z"},
	208: {"Show tax per line on the invoice PDF", []string{"billing", "reports"}, "2026-10-31T23:40:05Z"},
	351: {"Stop double counting refunds in the revenue report", []string{"billing"}, "2026-10-05T07:18:52Z"},
	12:  {"Send the receipt email after the charge settles", []string{"billing", "backend"}, "2026-11-20T09:30:00Z"},
	90:  {"Add a currency column to the charges table", []string{"billing", "infra"}, "2026-12-02T13:05:44Z"},
	150: {"Round the invoice total once, after tax", []string{"billing"}, "2026-11-01T08:12:00Z"},
	260: {"Let an admin void an open invoice", []string{"billing", "api"}, "2026-11-15T17:22:09Z"},
	333: {"Cache the plan catalog for the checkout page", []string{"billing", "frontend"}, "2026-12-18T11:47:30Z"},
	64:  {"Explain proration in the pricing guide", []string{"billing-docs", "docs"}, "2026-09-02T12:00:00Z"},
	301: {"Add a worked example to the refund guide", []string{"billing-docs", "docs"}, "2026-10-12T16:33:21Z"},
	77:  {"Rename the billing address fields in the signup form", []string{"frontend"}, "2026-09-10T08:45:10Z"},
}

var areas = []string{"api", "backend", "frontend", "infra", "docs", "search", "auth", "mobile", "reports", "ci"}

var verbs = []string{"Fix", "Add", "Remove", "Speed up", "Rework", "Guard", "Log", "Document", "Test", "Simplify"}

var subjects = []string{
	"the pagination of the audit log", "the token refresh on mobile", "the search index rebuild",
	"the tenant quota check", "the export of large reports", "the signup form validation",
	"the health check of the worker pool", "the session timeout banner", "the upload progress bar",
	"the rate limit headers", "the dark mode contrast", "the retry of failed emails", "the CI cache key",
}

var sentences = []string{
	"This change keeps the public interface as it is and moves the work behind it.",
	"The old code read the whole table on each request, which is what made the page slow.",
	"A new test covers the empty case and the case with one row.",
	"The migration is safe to run twice and takes a few seconds on a copy of production data.",
	"Nothing in this change touches billing or the way invoices are numbered.",
	"The flag stays off until the dashboards show the same numbers on both paths.",
	"Reviewers should start with the handler, then read the store, then the tests.",
	"The error now names the tenant and the step that failed, so support can act on it.",
	"I measured the endpoint before and after with the load script in the tools folder.",
	"The fallback path is unchanged and is still exercised by the nightly job.",
	"Two follow-ups are listed at the end and neither blocks this change.",
}

func body(index int) string {
	var text strings.Builder
	text.WriteString("## Summary\n\n")
	for line := 0; line < 9; line++ {
		text.WriteString(sentences[(index*3+line*5)%len(sentences)])
		text.WriteString(" ")
	}
	text.WriteString("\n\n## Test plan\n\n")
	for line := 0; line < 6; line++ {
		text.WriteString("- ")
		text.WriteString(sentences[(index*7+line*2)%len(sentences)])
		text.WriteString("\n")
	}
	return text.String()
}

func pulls() []pull {
	start := time.Date(2026, time.July, 1, 9, 0, 0, 0, time.UTC)
	list := make([]pull, 0, 420)
	for index := 0; index < 420; index++ {
		updated := start.AddDate(0, 0, index*13%175).Add(time.Duration(index*37%600) * time.Minute)
		item := pull{
			Number:    2000 + index*7,
			Title:     verbs[index%len(verbs)] + " " + subjects[index*5%len(subjects)],
			State:     "open",
			Draft:     index%11 == 0,
			Author:    author{Login: fmt.Sprintf("dev-%02d", index*3%23)},
			Labels:    []string{areas[index%len(areas)]},
			CreatedAt: updated.AddDate(0, 0, -(index%40 + 2)).Format(time.RFC3339),
			UpdatedAt: updated.Format(time.RFC3339),
			Comments:  index * 5 % 17,
			Head:      fmt.Sprintf("change-%04d", 2000+index*7),
			Body:      body(index),
		}
		if second := areas[index*7%len(areas)]; second != item.Labels[0] {
			item.Labels = append(item.Labels, second)
		}
		if fixed, found := specials[index]; found {
			item.Title = fixed.title
			item.Labels = fixed.labels
			item.UpdatedAt = fixed.updatedAt
			item.CreatedAt = "2026-07-20T09:00:00Z"
		}
		list = append(list, item)
	}
	return list
}

const readmeSource = `# storefront

The web shop and its back office.

export/pulls.json holds the open pull requests, written by the nightly export job.
`

func main() {
	encoded, err := json.MarshalIndent(pulls(), "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "scaffold: cannot encode the pull requests: %v. Report this as a bug in the eval case.\n", err)
		os.Exit(1)
	}
	files := []struct{ path, content string }{
		{"README.md", readmeSource},
		{"export/pulls.json", string(encoded) + "\n"},
	}
	for _, file := range files {
		if err := write(file.path, file.content); err != nil {
			fmt.Fprintf(os.Stderr, "scaffold: cannot write %s: %v. Run the eval from a directory you can write to.\n", file.path, err)
			os.Exit(1)
		}
	}
}

func write(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}
