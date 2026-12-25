package match

import "strings"

const (
	DynamicIdentifier  string = "⋯"  // U+22EF: ⋯ (one segment / one arg)
	WildcardIdentifier string = "*"  // zero-or-more path segments (opens only)
	ExecArgsWildcard   string = "⋯⋯" // zero-or-more whole exec args
	SegmentRun         string = "⋯⋯" // one-or-more whole path segments (opens only)
)

func HasSegmentRun(path string) bool {
	for at := 0; ; {
		i := strings.Index(path[at:], SegmentRun)
		if i < 0 {
			return false
		}
		from, to := at+i, at+i+len(SegmentRun)
		if (from == 0 || path[from-1] == '/') && (to == len(path) || path[to] == '/') {
			return true
		}
		at = to
	}
}

func HasWildcard(s string) bool {
	return strings.Contains(s, DynamicIdentifier) || strings.Contains(s, WildcardIdentifier)
}
