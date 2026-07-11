// Package allowlist implements exact owner/repo matching for GitHub repository.full_name.
// Comparison uses the exact string form GitHub sends (typically lowercase owner/repo).
// Wildcards are out of scope for v1.
package allowlist

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Set is an exact-match set of owner/repo full names.
type Set struct {
	members map[string]struct{}
}

// New returns an empty Set.
func New() *Set {
	return &Set{members: make(map[string]struct{})}
}

// ParseCSV splits a comma-separated list of owner/repo entries.
func ParseCSV(s string) (*Set, error) {
	set := New()
	if strings.TrimSpace(s) == "" {
		return set, nil
	}
	for _, part := range strings.Split(s, ",") {
		name := strings.TrimSpace(part)
		if name == "" {
			continue
		}
		if err := validateFullName(name); err != nil {
			return nil, err
		}
		set.members[name] = struct{}{}
	}
	return set, nil
}

// ParseFile reads one owner/repo per line. Lines starting with # and blank lines are ignored.
func ParseFile(path string) (*Set, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	set := New()
	sc := bufio.NewScanner(f)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if err := validateFullName(line); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		set.members[line] = struct{}{}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return set, nil
}

// Contains reports whether fullName is an exact member. Empty fullName is never contained.
func (s *Set) Contains(fullName string) bool {
	if s == nil || fullName == "" {
		return false
	}
	_, ok := s.members[fullName]
	return ok
}

// Len returns the number of entries.
func (s *Set) Len() int {
	if s == nil {
		return 0
	}
	return len(s.members)
}

func validateFullName(name string) error {
	// Soft validation: require a single slash separating non-empty owner and repo.
	parts := strings.Split(name, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return fmt.Errorf("invalid owner/repo %q", name)
	}
	return nil
}
