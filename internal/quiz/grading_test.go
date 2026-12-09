package quiz

import "testing"

func TestGradeSelection(t *testing.T) {
	cases := []struct {
		name                string
		expected, submitted []string
		want, invalid       bool
	}{
		{"correct", []string{"a"}, []string{"a"}, true, false},
		{"wrong", []string{"a"}, []string{"b"}, false, false},
		{"unordered", []string{"a", "b"}, []string{"b", "a"}, true, false},
		{"partial", []string{"a", "b"}, []string{"a"}, false, false},
		{"duplicate", []string{"a"}, []string{"a", "a"}, false, true},
		{"empty key", nil, nil, false, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := GradeSelection(c.expected, c.submitted)
			if got != c.want || (err != nil) != c.invalid {
				t.Fatalf("got %v, %v", got, err)
			}
		})
	}
}
