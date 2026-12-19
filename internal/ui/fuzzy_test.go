package ui

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

func TestFilterKeepsHeaderlessListInView(t *testing.T) {
	labels := []string{"Run everything", "Packages", "Quit"}
	opts := make([]huh.Option[string], len(labels))
	for i, l := range labels {
		opts[i] = huh.NewOption(l, l)
	}
	f := newFilterSelect("", opts, labels)
	f.WithHeight(lipgloss.Height(f.View()))
	press := func(k tea.KeyPressMsg) string {
		t.Helper()
		f.Update(k)
		return ansi.ReplaceAllString(f.View(), "")
	}
	if view := press(tea.KeyPressMsg{Code: '/', Text: "/"}); !strings.Contains(view, "Quit") || !strings.Contains(view, "/") {
		t.Errorf("after /, the view lost the last option or the filter:\n%s", view)
	}
	if view := press(tea.KeyPressMsg{Code: tea.KeyBackspace}); strings.Contains(view, "/") || !strings.Contains(view, "Quit") {
		t.Errorf("after / and backspace, the view still shows / or lost the last option:\n%s", view)
	}
}

func TestMatch(t *testing.T) {
	for _, tc := range []struct {
		query, text string
		score       int
		ok          bool
	}{
		{"", "anything", 0, true},
		{"", "", 0, true},
		{"x", "", 0, false},
		{"kctl", "kubectl", 10, true},
		{"KUB", "kubectl", 9, true},
		{"gd", "git-delta", 6, true},
		{"gd", "gitdiff", 4, true},
		{"ba", "ab", 0, false},
		{"aa", "a", 0, false},
		{"é", "café", 1, true},
	} {
		score, ok := match(tc.query, tc.text)
		if ok != tc.ok || (ok && score != tc.score) {
			t.Errorf("match(%q, %q) = (%d, %v), want (%d, %v)", tc.query, tc.text, score, ok, tc.score, tc.ok)
		}
	}
}

func TestRank(t *testing.T) {
	texts := []string{"golang", "git", "lazygit", "gh", "go-task", "bat"}
	for _, tc := range []struct {
		query string
		want  []int
	}{
		{"", []int{0, 1, 2, 3, 4, 5}},
		{"g", []int{0, 1, 3, 4, 2}},
		{"gt", []int{4, 1, 2}},
		{"git", []int{1, 2}},
		{"zz", nil},
	} {
		if got := rank(tc.query, texts); !slices.Equal(got, tc.want) {
			t.Errorf("rank(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
}

func subsequence(query, text string) bool {
	q := []rune(strings.ToLower(query))
	for _, r := range strings.ToLower(text) {
		if len(q) > 0 && r == q[0] {
			q = q[1:]
		}
	}
	return len(q) == 0
}

func FuzzMatch(f *testing.F) {
	f.Fuzz(func(t *testing.T, query, text string) {
		if !utf8.ValidString(query) || !utf8.ValidString(text) {
			return
		}
		score, ok := match(query, text)
		n := utf8.RuneCountInString(query)
		if ok && (score < n || score > 5*n) {
			t.Errorf("match(%q, %q) score %d is outside [%d, %d]", query, text, score, n, 5*n)
		}
		if _, self := match(text, text); !self {
			t.Errorf("match(%q, %q) found no match of a text in itself", text, text)
		}
		if strings.ToLower(query) == query && strings.ToLower(text) == text && ok != subsequence(query, text) {
			t.Errorf("match(%q, %q) = %v, but the subsequence check says %v", query, text, ok, !ok)
		}
		if ok && n > 0 {
			shorter := string([]rune(query)[:n-1])
			if _, okShort := match(shorter, text); !okShort {
				t.Errorf("match(%q, %q) matched, but the shorter %q did not", query, text, shorter)
			}
		}
		texts := []string{text, query, query + text, ""}
		got := rank(query, texts)
		seen := map[int]bool{}
		for _, i := range got {
			if seen[i] {
				t.Errorf("rank(%q, %q) listed %d twice: %v", query, texts, i, got)
			}
			seen[i] = true
			if _, hit := match(query, texts[i]); !hit {
				t.Errorf("rank(%q, %q) listed %d, which does not match", query, texts, i)
			}
		}
		if !seen[1] || !seen[2] {
			t.Errorf("rank(%q, %q) = %v, want it to hold 1 and 2", query, texts, got)
		}
	})
}
