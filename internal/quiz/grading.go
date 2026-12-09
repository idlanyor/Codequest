package quiz

import (
	"errors"
	"sort"
	"strings"
)

// GradeSelection compares option IDs, rejecting duplicate submissions.
func GradeSelection(expected, submitted []string) (bool, error) {
	if len(expected) == 0 {
		return false, errors.New("empty answer key")
	}
	normalize := func(values []string) ([]string, error) {
		seen := map[string]bool{}
		out := append([]string(nil), values...)
		for _, v := range out {
			if strings.TrimSpace(v) == "" || seen[v] {
				return nil, errors.New("empty or duplicate option ID")
			}
			seen[v] = true
		}
		sort.Strings(out)
		return out, nil
	}
	a, err := normalize(expected)
	if err != nil {
		return false, err
	}
	b, err := normalize(submitted)
	if err != nil {
		return false, err
	}
	if len(a) != len(b) {
		return false, nil
	}
	for i := range a {
		if a[i] != b[i] {
			return false, nil
		}
	}
	return true, nil
}
