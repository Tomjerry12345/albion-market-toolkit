// Package items maps item ids <-> unique names (and display names) using a
// local items.txt file ("<index>: <UniqueName> : <Localized Name>"). It never
// touches the network: put the file in the data folder yourself.
package items

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

// Names holds the loaded item table.
type Names struct {
	path   string
	loaded atomic.Bool
	mu     sync.RWMutex
	unique map[int]string
	index  map[string]int
	disp   map[string]string
}

// NewNames creates a Names that reads from path (call Load to read it).
func NewNames(path string) *Names {
	return &Names{path: path, unique: map[int]string{}, index: map[string]int{}, disp: map[string]string{}}
}

// Path is the file this table loads from.
func (n *Names) Path() string { return n.path }

// Loaded reports whether items.txt has been read successfully.
func (n *Names) Loaded() bool { return n.loaded.Load() }

// Load reads the file. Missing or empty file => false (can be retried later).
func (n *Names) Load() bool {
	f, err := os.Open(n.path)
	if err != nil {
		return false
	}
	defer f.Close()
	unique := map[int]string{}
	index := map[string]int{}
	disp := map[string]string{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		parts := strings.SplitN(sc.Text(), ":", 3)
		if len(parts) < 2 {
			continue
		}
		id, err := strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			continue
		}
		u := strings.TrimSpace(parts[1])
		if u == "" {
			continue
		}
		unique[id] = u
		index[u] = id
		if len(parts) == 3 {
			if d := strings.TrimSpace(parts[2]); d != "" {
				disp[u] = d
			}
		}
	}
	if len(unique) == 0 {
		return false
	}
	n.mu.Lock()
	n.unique, n.index, n.disp = unique, index, disp
	n.mu.Unlock()
	n.loaded.Store(true)
	return true
}

// UniqueName resolves a numeric item id.
func (n *Names) UniqueName(id int) (string, bool) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	u, ok := n.unique[id]
	return u, ok
}

// Index resolves a unique name to its numeric id.
func (n *Names) Index(unique string) (int, bool) {
	n.mu.RLock()
	defer n.mu.RUnlock()
	i, ok := n.index[unique]
	return i, ok
}

// Display returns the localized name of a unique name ("" if unknown). For an
// enchanted variant without its own entry ("T4_BAG@2") it falls back to the base
// item and appends ".2".
func (n *Names) Display(unique string) string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	if d := n.disp[unique]; d != "" {
		return d
	}
	if i := strings.LastIndex(unique, "@"); i > 0 {
		if d := n.disp[unique[:i]]; d != "" {
			return d + " ." + unique[i+1:]
		}
	}
	return ""
}

// Count is the number of known items.
func (n *Names) Count() int {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return len(n.unique)
}
