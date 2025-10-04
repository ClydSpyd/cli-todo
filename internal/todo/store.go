package todo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Store struct {
	Path string
}

// DefaultPath chooses an OS-appropriate config file path.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir() // ~/.config on Linux, ~/Library/Application Support on macOS, %AppData% on Windows
	if err != nil {
		return "", err
	}
	// fmt.Println(dir)
	// /Users/davecdavelydesdale/Library/Application Support
	dir = filepath.Join(dir, "todo")
	// fmt.Println(dir)
	// /Users/davecdavelydesdale/Library/Application Support/todo
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "todos.json"), nil
}

func (s Store) Load() ([]Task, error) {
	b, err := os.ReadFile(s.Path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []Task{}, nil // first run: no file yet
		}
		return nil, err
	}
	if len(b) == 0 {
		return []Task{}, nil
	}
	var tasks []Task
	if err := json.Unmarshal(b, &tasks); err != nil {
		return nil, fmt.Errorf("decode %s: %w", s.Path, err)
	}
	return tasks, nil
}

func (s Store) List(includeDone bool) ([]Task, error) {
	tasks, err := s.Load()
	if err != nil {
		return nil, err
	}
	out := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		if includeDone || !t.Done {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		// Pending first, then by creation time
		if out[i].Done != out[j].Done {
			return !out[i].Done && out[j].Done
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (s Store) Save(tasks []Task) error {
	tmp := s.Path + ".tmp"
	b, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.Path) // atomic-ish save
}

func nextID(tasks []Task) int {
	max := 0
	for _, t := range tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func (s Store) Add(title string) (Task, error) {
	tasks, err := s.Load()
	if err != nil {
		return Task{}, err
	}
	t := Task{
		ID:        nextID(tasks),
		Title:     title,
		CreatedAt: time.Now().UTC(),
	}
	tasks = append(tasks, t)
	if err := s.Save(tasks); err != nil {
		return Task{}, err
	}
	return t, nil
}

func (s Store) SetDone(id int, done bool) (Task, error) {
	tasks, err := s.Load()
	if err != nil {
		return Task{}, err
	}
	for i := range tasks {
		if tasks[i].ID == id {
			if done {
				tasks[i].MarkDone()
			} else {
				tasks[i].Done = false
				tasks[i].CompletedAt = nil
			}
			if err := s.Save(tasks); err != nil {
				return Task{}, err
			}
			return tasks[i], nil
		}
	}
	return Task{}, fmt.Errorf("task %d not found", id)
}

func (s Store) Delete(id int) (bool, error) {
	tasks, err := s.Load()
	if err != nil {
		return false, err
	}
	out := tasks[:0]
	removed := false
	for _, t := range tasks {
		if t.ID == id {
			removed = true
			continue
		}
		out = append(out, t)
	}
	if !removed {
		return false, fmt.Errorf("task %d not found", id)
	}
	if err := s.Save(out); err != nil {
		return false, err
	}
	return true, nil
}

func (s Store) ClearCompleted() (int, error) {
	tasks, err := s.Load()
	if err != nil {
		return 0, err
	}
	out := tasks[:0]
	removed := 0
	for _, t := range tasks {
		if t.Done {
			removed++
			continue
		}
		out = append(out, t)
	}
	if err := s.Save(out); err != nil {
		return 0, err
	}
	return removed, nil
}
