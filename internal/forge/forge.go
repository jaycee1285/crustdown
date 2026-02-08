package forge

import (
	"fmt"
	"net/http"

	"crustdown/internal/location"
)

const userAgent = "crustdown v0.1.0"

// URL format templates for each forge.
var ForgeURLTemplates = map[string]string{
	"github":    "https://raw.githubusercontent.com/%s/%s/%s/%s",
	"gitlab":    "https://gitlab.com/%s/%s/-/raw/%s/%s",
	"bitbucket": "https://bitbucket.org/%s/%s/raw/%s/%s",
	"codeberg":  "https://codeberg.org/%s/%s/raw//branch/%s/%s",
}

// ResolveMsg is returned when a forge URL resolves successfully.
type ResolveMsg struct {
	Location location.Location
}

// ResolveFailedMsg is returned when no valid forge URL was found.
type ResolveFailedMsg struct {
	Forge string
	Owner string
	Repo  string
}

// ResolveURL probes for a valid raw URL on the given forge.
// Tries the specified branch, or "main" then "master" if branch is empty.
// Returns a ResolveMsg or ResolveFailedMsg.
func ResolveURL(forge, owner, repo, branch, file string) func() any {
	return func() any {
		tmpl, ok := ForgeURLTemplates[forge]
		if !ok {
			return ResolveFailedMsg{Forge: forge, Owner: owner, Repo: repo}
		}

		if file == "" {
			file = "README.md"
		}

		branches := []string{"main", "master"}
		if branch != "" {
			branches = []string{branch}
		}

		for _, b := range branches {
			rawURL := fmt.Sprintf(tmpl, owner, repo, b, file)
			if probeURL(rawURL) {
				loc, err := location.FromURL(rawURL)
				if err != nil {
					continue
				}
				return ResolveMsg{Location: loc}
			}
		}

		return ResolveFailedMsg{Forge: forge, Owner: owner, Repo: repo}
	}
}

// probeURL sends a HEAD request and returns true if the status is 200.
func probeURL(url string) bool {
	req, err := http.NewRequest("HEAD", url, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", userAgent)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == 200
}
