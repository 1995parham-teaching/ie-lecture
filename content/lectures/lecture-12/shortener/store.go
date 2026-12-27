package main

import "sync"

type Link struct {
	Code string `json:"code"`
	URL  string `json:"url"`
	Hits int    `json:"hits"`
}

// Store keeps the links in memory.
type Store struct {
	mu    sync.RWMutex
	links map[string]*Link
}

func NewStore() *Store {
	return &Store{links: make(map[string]*Link)}
}

func (s *Store) Add(code, url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.links[code] = &Link{Code: code, URL: url}
}

// Visit returns the link and counts one hit.
func (s *Store) Visit(code string) (*Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	link, ok := s.links[code]
	if ok {
		link.Hits++
	}
	return link, ok
}
