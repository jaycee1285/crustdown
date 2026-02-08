package data

import (
	"encoding/json"
	"os"
	"sort"
	"strings"

	"crustdown/internal/location"
)

// Bookmark represents a saved document location.
type Bookmark struct {
	Title    string
	Location location.Location
}

// SaveBookmarks writes bookmarks to disk.
func SaveBookmarks(bookmarks []Bookmark) error {
	if err := EnsureDataDir(); err != nil {
		return err
	}

	// Serialize as [[title, location], ...]
	entries := make([][2]string, len(bookmarks))
	for i, bm := range bookmarks {
		entries[i] = [2]string{bm.Title, bm.Location.String()}
	}

	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataPath("bookmarks.json"), data, 0o644)
}

// LoadBookmarks reads bookmarks from disk.
func LoadBookmarks() []Bookmark {
	raw, err := os.ReadFile(dataPath("bookmarks.json"))
	if err != nil {
		return nil
	}

	var entries [][2]string
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil
	}

	bookmarks := make([]Bookmark, 0, len(entries))
	for _, e := range entries {
		var loc location.Location
		if location.IsLikelyURL(e[1]) {
			loc, err = location.FromURL(e[1])
			if err != nil {
				continue
			}
		} else {
			loc = location.FromPath(e[1])
		}
		bookmarks = append(bookmarks, Bookmark{Title: e[0], Location: loc})
	}

	return bookmarks
}

// SortBookmarks sorts bookmarks alphabetically by title.
func SortBookmarks(bookmarks []Bookmark) {
	sort.Slice(bookmarks, func(i, j int) bool {
		return strings.ToLower(bookmarks[i].Title) < strings.ToLower(bookmarks[j].Title)
	})
}
