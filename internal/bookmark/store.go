package bookmark

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrNotFound is returned when a bookmark ID does not exist in the store.
var ErrNotFound = errors.New("bookmark not found")

type Bookmark struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	mu        sync.RWMutex
	bookmarks map[string]Bookmark
	nextID    int
}

func NewStore() *Store {
	return &Store{
		bookmarks: make(map[string]Bookmark),
	}
}

func (s *Store) Create(url, title string, tags []string) Bookmark {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.nextID++
	b := Bookmark{
		ID:        strconv.Itoa(s.nextID),
		URL:       url,
		Title:     title,
		Tags:      normalizeTags(tags),
		CreatedAt: time.Now().UTC(),
	}

	s.bookmarks[b.ID] = b
	return cloneBookmark(b)
}

func (s *Store) Get(id string) (Bookmark, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	b, ok := s.bookmarks[id]
	if !ok {
		return Bookmark{}, ErrNotFound
	}
	return cloneBookmark(b), nil
}

func (s *Store) List(tag string) []Bookmark {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filter := strings.ToLower(strings.TrimSpace(tag))
	result := make([]Bookmark, 0, len(s.bookmarks))

	for _, b := range s.bookmarks {
		if filter == "" || slices.Contains(b.Tags, filter) {
			result = append(result, cloneBookmark(b))
		}
	}

	// Keep output order deterministic (sorted by ID ascending).
	slices.SortFunc(result, func(a, b Bookmark) int {
		ai, _ := strconv.Atoi(a.ID)
		bi, _ := strconv.Atoi(b.ID)
		return ai - bi
	})

	return result
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.bookmarks[id]; !ok {
		return ErrNotFound
	}
	delete(s.bookmarks, id)
	return nil
}

func normalizeTags(tags []string) []string {
	clean := make([]string, 0, len(tags))
	for _, t := range tags {
		t = strings.ToLower(strings.TrimSpace(t))
		if t != "" && !slices.Contains(clean, t) {
			clean = append(clean, t)
		}
	}
	return clean
}

// cloneBookmark copies the Tags slice so callers cannot mutate
// the store's internal data after the mutex is unlocked.
func cloneBookmark(b Bookmark) Bookmark {
	b.Tags = slices.Clone(b.Tags)
	return b
}
