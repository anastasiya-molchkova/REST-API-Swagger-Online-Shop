package db

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed queries/*.sql
var queriesFS embed.FS

type QueryStore struct {
	queries map[string]string
}

func NewQueryStore() (*QueryStore, error) {
	store := &QueryStore{
		queries: make(map[string]string),
	}

	err := fs.WalkDir(queriesFS, "queries", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".sql") {
			return nil
		}

		content, err := queriesFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}

		if err := store.parseFile(string(content)); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}
	return store, nil
}

func (s *QueryStore) parseFile(content string) error {
	lines := strings.Split(content, "\n")
	var currentName string
	var currentSQL []string

	saveCurrent := func() {
		if currentName != "" {
			sqlText := strings.TrimSpace(strings.Join(currentSQL, "\n"))
			if sqlText != "" {
				s.queries[currentName] = sqlText
			}
		}
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- ") {
			saveCurrent()
			currentName = strings.TrimSpace(strings.TrimPrefix(trimmed, "-- "))
			currentSQL = nil
		} else {
			currentSQL = append(currentSQL, line)
		}
	}
	saveCurrent()

	return nil
}

func (s *QueryStore) Get(name string) (string, error) {
	q, ok := s.queries[name]
	if !ok {
		return "", fmt.Errorf("sql query %q not found", name)
	}
	return q, nil
}
