package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

const defaultLimit = 8

type Suggestion struct {
	Text      string    `json:"text"`
	Frequency int       `json:"frequency"`
	LastSeen  time.Time `json:"last_seen"`
	URL       string    `json:"url"`
}

type Result struct {
	Text      string    `json:"text"`
	Score     int       `json:"score"`
	Frequency int       `json:"frequency"`
	LastSeen  time.Time `json:"last_seen"`
	URL       string    `json:"url"`
}

type node struct {
	children map[rune]*node
	entries  []int
}

type Engine struct {
	mu          sync.RWMutex
	root        *node
	suggestions []Suggestion
}

func New() *Engine {
	return &Engine{root: &node{children: make(map[rune]*node)}}
}

func LoadSuggestionsFromFile(path string) ([]Suggestion, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read data file: %w", err)
	}

	var suggestions []Suggestion
	if err := json.Unmarshal(data, &suggestions); err != nil {
		return nil, fmt.Errorf("decode suggestions: %w", err)
	}

	return suggestions, nil
}

func LoadFromFile(path string) (*Engine, error) {
	suggestions, err := LoadSuggestionsFromFile(path)
	if err != nil {
		return nil, err
	}

	eng := New()
	if err := eng.Build(suggestions); err != nil {
		return nil, err
	}
	return eng, nil
}

func (e *Engine) Build(suggestions []Suggestion) error {
	if len(suggestions) == 0 {
		return errors.New("no suggestions provided")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	e.root = &node{children: make(map[rune]*node)}
	e.suggestions = make([]Suggestion, 0, len(suggestions))
	seen := make(map[string]struct{}, len(suggestions))

	for _, suggestion := range suggestions {
		text := strings.TrimSpace(strings.ToLower(suggestion.Text))
		if text == "" {
			continue
		}
		if _, exists := seen[text]; exists {
			continue
		}
		seen[text] = struct{}{}
		suggestion.Text = text
		e.suggestions = append(e.suggestions, suggestion)
	}

	if len(e.suggestions) == 0 {
		return errors.New("no valid suggestions after normalization")
	}

	for idx, suggestion := range e.suggestions {
		e.insert(suggestion.Text, idx)
	}
	return nil
}

func (e *Engine) insert(text string, idx int) {
	cur := e.root
	for _, r := range text {
		child, ok := cur.children[r]
		if !ok {
			child = &node{children: make(map[rune]*node)}
			cur.children[r] = child
		}
		cur = child
		cur.entries = append(cur.entries, idx)
	}
}

func (e *Engine) Suggest(query string, limit int) []Result {
	query = strings.TrimSpace(strings.ToLower(query))
	if query == "" {
		return nil
	}
	if limit <= 0 {
		limit = defaultLimit
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	cur := e.root
	for _, r := range query {
		next, ok := cur.children[r]
		if !ok {
			return nil
		}
		cur = next
	}

	results := make([]Result, 0, len(cur.entries))
	for _, idx := range cur.entries {
		s := e.suggestions[idx]
		results = append(results, Result{
			Text:      s.Text,
			Score:     rank(query, s),
			Frequency: s.Frequency,
			LastSeen:  s.LastSeen,
			URL:       s.URL,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		if results[i].Frequency != results[j].Frequency {
			return results[i].Frequency > results[j].Frequency
		}
		return results[i].Text < results[j].Text
	})

	if len(results) > limit {
		results = results[:limit]
	}
	return results
}

func rank(query string, suggestion Suggestion) int {
	score := suggestion.Frequency

	if strings.HasPrefix(suggestion.Text, query) {
		score += 25
	}
	if suggestion.Text == query {
		score += 100
	}

	age := time.Since(suggestion.LastSeen)
	switch {
	case age <= 24*time.Hour:
		score += 20
	case age <= 7*24*time.Hour:
		score += 10
	case age <= 30*24*time.Hour:
		score += 4
	}

	return score
}
