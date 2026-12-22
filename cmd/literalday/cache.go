package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// fetchMemo remembers URLs fetched by this process but absent from the cache
// files, so that each is requested once.
type fetchMemo struct{ m, t sync.Map } // URL -> func() OGP, URL -> func() Tweet

func newFetchMemo() *fetchMemo { return &fetchMemo{} }

// jsonCache is what was fetched per URL, kept in a file under data/.
type jsonCache[T any] struct {
	file     string
	label    string // what a warning calls an entry
	fetch    func(u string) (T, error)
	onLookup func(*T) // adjusts an entry fetched for one build; may be nil
	onStore  func(*T) // adjusts an entry before it is recorded; may be nil
	memo     *sync.Map
	mu       sync.Mutex // guards entries while fetchAll adds to it
	entries  map[string]T
}

// load reads the cache file; a missing one is an empty cache.
func (c *jsonCache[T]) load() error {
	c.entries = map[string]T{}
	b, err := os.ReadFile(c.file)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &c.entries)
}

func (c *jsonCache[T]) save() error {
	b, err := json.MarshalIndent(c.entries, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(c.file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(c.file, append(b, '\n'), 0o644)
}

// lookup uses the cache and fetches unknown URLs without storing them on disk.
func (c *jsonCache[T]) lookup(u string) T {
	if v, ok := c.entries[u]; ok {
		return v
	}
	once, _ := c.memo.LoadOrStore(u, sync.OnceValue(func() T {
		v, err := c.fetch(u)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: %s %s: %v\n", c.label, u, err)
		}
		if c.onLookup != nil {
			c.onLookup(&v)
		}
		return v
	}))
	return once.(func() T)()
}

// store fetches one URL into the cache. Temporary failures are not recorded.
func (c *jsonCache[T]) store(u string) {
	v, err := c.fetch(u)
	if err != nil {
		fmt.Printf("failed %s: %v\n", u, err)
	}
	if transient(err) {
		return
	}
	if c.onStore != nil {
		c.onStore(&v)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[u] = v
}
