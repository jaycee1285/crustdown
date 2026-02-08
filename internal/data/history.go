package data

import (
	"encoding/json"
	"os"

	"crustdown/internal/location"
)

const MaxHistoryLength = 256

// BrowsingHistory maintains a navigable history of visited locations.
type BrowsingHistory struct {
	entries []location.Location
	current int // index of current position, -1 if empty
}

// NewBrowsingHistory creates an empty history.
func NewBrowsingHistory() *BrowsingHistory {
	return &BrowsingHistory{current: -1}
}

// Remember adds a location to the history, truncating any forward entries.
func (h *BrowsingHistory) Remember(loc location.Location) {
	// Truncate forward history
	if h.current >= 0 && h.current < len(h.entries)-1 {
		h.entries = h.entries[:h.current+1]
	}

	h.entries = append(h.entries, loc)
	h.current = len(h.entries) - 1

	// Enforce maximum length
	if len(h.entries) > MaxHistoryLength {
		excess := len(h.entries) - MaxHistoryLength
		h.entries = h.entries[excess:]
		h.current -= excess
		if h.current < 0 {
			h.current = 0
		}
	}
}

// Back moves to the previous location. Returns the location and true if moved.
func (h *BrowsingHistory) Back() (location.Location, bool) {
	if h.current <= 0 {
		return location.Location{}, false
	}
	h.current--
	return h.entries[h.current], true
}

// Forward moves to the next location. Returns the location and true if moved.
func (h *BrowsingHistory) Forward() (location.Location, bool) {
	if h.current >= len(h.entries)-1 {
		return location.Location{}, false
	}
	h.current++
	return h.entries[h.current], true
}

// Current returns the current location, or zero if empty.
func (h *BrowsingHistory) Current() (location.Location, bool) {
	if h.current < 0 || h.current >= len(h.entries) {
		return location.Location{}, false
	}
	return h.entries[h.current], true
}

// Locations returns all history entries.
func (h *BrowsingHistory) Locations() []location.Location {
	result := make([]location.Location, len(h.entries))
	copy(result, h.entries)
	return result
}

// Delete removes the entry at the given index.
func (h *BrowsingHistory) Delete(index int) {
	if index < 0 || index >= len(h.entries) {
		return
	}
	h.entries = append(h.entries[:index], h.entries[index+1:]...)
	if h.current >= len(h.entries) {
		h.current = len(h.entries) - 1
	}
}

// Clear removes all history entries.
func (h *BrowsingHistory) Clear() {
	h.entries = nil
	h.current = -1
}

// Len returns the number of history entries.
func (h *BrowsingHistory) Len() int {
	return len(h.entries)
}

// LoadFrom replaces the history with the given locations.
func (h *BrowsingHistory) LoadFrom(locs []location.Location) {
	h.entries = locs
	if len(locs) > 0 {
		h.current = len(locs) - 1
	} else {
		h.current = -1
	}
}

// SaveHistory writes the history to disk.
func SaveHistory(h *BrowsingHistory) error {
	if err := EnsureDataDir(); err != nil {
		return err
	}

	locs := h.Locations()
	strs := make([]string, len(locs))
	for i, loc := range locs {
		strs[i] = loc.String()
	}

	data, err := json.MarshalIndent(strs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataPath("history.json"), data, 0o644)
}

// LoadHistory reads the history from disk.
func LoadHistory() *BrowsingHistory {
	h := NewBrowsingHistory()

	raw, err := os.ReadFile(dataPath("history.json"))
	if err != nil {
		return h
	}

	var strs []string
	if err := json.Unmarshal(raw, &strs); err != nil {
		return h
	}

	locs := make([]location.Location, 0, len(strs))
	for _, s := range strs {
		if location.IsLikelyURL(s) {
			loc, err := location.FromURL(s)
			if err == nil {
				locs = append(locs, loc)
			}
		} else {
			locs = append(locs, location.FromPath(s))
		}
	}

	h.LoadFrom(locs)
	return h
}
