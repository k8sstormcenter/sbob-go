package collapse

import (
	"slices"
	"strings"
	"testing"

	"github.com/k8sstormcenter/sbob-go/match"
)

func allWords(alphabet []string, longest int) []string {
	var out []string
	last := []string{""}
	for n := 0; n < longest; n++ {
		var next []string
		for _, w := range last {
			for _, a := range alphabet {
				next = append(next, w+"/"+a)
			}
		}
		out = append(out, next...)
		last = next
	}
	return out
}

func TestSegmentsCoverIsSoundWithRuns(t *testing.T) {
	patterns := allWords([]string{"a", "⋯", "⋯⋯", "*"}, 4)
	paths := allWords([]string{"a", "b"}, 6)
	hits := make([][]bool, len(patterns))
	for i, p := range patterns {
		hits[i] = make([]bool, len(paths))
		for j, path := range paths {
			hits[i][j] = match.CompareDynamic(p, path)
		}
	}
	covers := 0
	for i, broad := range patterns {
		for k, narrow := range patterns {
			if i == k || !segmentsCover(match.SplitPath(broad), match.SplitPath(narrow)) {
				continue
			}
			covers++
			for j := range paths {
				if hits[k][j] && !hits[i][j] {
					t.Fatalf("%s is said to cover %s, but only the second matches %s", broad, narrow, paths[j])
				}
			}
		}
	}
	if covers == 0 {
		t.Fatal("no pattern covers another")
	}
}

func TestFoldingOpensKeepsWhatARunAdmits(t *testing.T) {
	patterns := allWords([]string{"a", "⋯", "⋯⋯", "*"}, 3)
	paths := allWords([]string{"a", "b"}, 5)
	for _, p := range patterns {
		for _, q := range patterns {
			if p == q || !match.HasSegmentRun(p+q) {
				continue
			}
			got := ConsolidateOpens([]Open{{Path: p}, {Path: q}, {Path: "/a/b"}}, nil)
			for _, path := range paths {
				before := path == "/a/b" || match.CompareDynamic(p, path) || match.CompareDynamic(q, path)
				after := slices.ContainsFunc(got, func(o Open) bool { return match.CompareDynamic(o.Path, path) })
				if before != after {
					t.Fatalf("%s + %s folded to %v: %s was %v, is %v", p, q, got, path, before, after)
				}
			}
		}
	}
}

func TestAnalyzeOpensLeavesRunsAlone(t *testing.T) {
	opens := []Open{{Path: "/srv/⋯⋯/⋯/x", Flags: []string{"O_RDONLY"}}, {Path: "/etc/nginx/⋯⋯", Flags: []string{"O_RDONLY"}}}
	for i := 0; i < 200; i++ {
		opens = append(opens, Open{Path: "/etc/nginx/f" + strings.Repeat("i", i), Flags: []string{"O_RDONLY"}})
	}
	got, err := AnalyzeOpens(opens, NewPathAnalyzer(50), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/srv/⋯⋯/⋯/x", "/etc/nginx/⋯⋯"} {
		if !slices.ContainsFunc(got, func(o Open) bool { return o.Path == want }) {
			t.Errorf("%s is gone: %v", want, got)
		}
	}
}
