package match

import (
	"regexp"
	"strings"
	"testing"
)

func words(alphabet []string, longest int) [][]string {
	var out [][]string
	last := [][]string{nil}
	for n := 0; n < longest; n++ {
		var next [][]string
		for _, w := range last {
			for _, a := range alphabet {
				next = append(next, append(append([]string{}, w...), a))
			}
		}
		out = append(out, next...)
		last = next
	}
	return out
}

func reference(p, r []string) bool {
	if len(p) == 0 {
		return len(r) == 0
	}
	from, to := 1, 1
	switch {
	case p[0] == "*" && len(p) > 1:
		from, to = 0, len(r)
	case p[0] == "*", p[0] == "⋯⋯":
		to = len(r)
	case p[0] == "⋯":
	case p[0] == "a⋯":
		if len(r) == 0 || len(r[0]) < 2 || r[0][0] != 'a' {
			return false
		}
	default:
		if len(r) == 0 || r[0] != p[0] {
			return false
		}
	}
	for k := from; k <= to && k <= len(r); k++ {
		if reference(p[1:], r[k:]) {
			return true
		}
	}
	return false
}

func TestSegmentRunAgainstReference(t *testing.T) {
	paths := words([]string{"a", "b", "ab"}, 5)
	hits := 0
	for _, p := range words([]string{"a", "b", "a⋯", "⋯", "⋯⋯", "*"}, 4) {
		pattern := "/" + strings.Join(p, "/")
		rx := regexp.MustCompile(PathRegexp(pattern))
		for _, r := range paths {
			path := "/" + strings.Join(r, "/")
			want := reference(p, r)
			if want {
				hits++
			}
			if got := CompareDynamic(pattern, path); got != want {
				t.Fatalf("CompareDynamic(%q, %q) = %v, want %v", pattern, path, got, want)
			}
			if got := rx.MatchString(path); got != want {
				t.Fatalf("PathRegexp(%q) = %q on %q: %v, want %v", pattern, rx, path, got, want)
			}
		}
	}
	if hits == 0 {
		t.Fatal("nothing matched")
	}
}

func TestSegmentRunCases(t *testing.T) {
	for _, c := range []struct {
		pattern, path string
		want          bool
	}{
		{"/etc/nginx/⋯⋯", "/etc/nginx/nginx.conf", true},
		{"/etc/nginx/⋯⋯", "/etc/nginx/conf.d/a/b.conf", true},
		{"/etc/nginx/⋯⋯", "/etc/nginx", false},
		{"/etc/nginx/⋯⋯", "/etc/nginx/", false},
		{"/etc/nginx/⋯⋯", "/etc/nginx2/a", false},
		{"/x/⋯⋯/y", "/x/y", false},
		{"/x/⋯⋯/y", "/x/a/y", true},
		{"/x/⋯⋯/y", "/x/a/b/y", true},
		{"/x/⋯⋯/y", "/x/y/y", true},
		{"/x/a⋯⋯b", "/x/aab", false},
		{"/x/a⋯⋯b", "/x/a/b", false},
		{"/⋯⋯", "/", false},
	} {
		if got := CompareDynamic(c.pattern, c.path); got != c.want {
			t.Errorf("CompareDynamic(%q, %q) = %v, want %v", c.pattern, c.path, got, c.want)
		}
	}
}

func TestSegmentRunIsForOpensOnly(t *testing.T) {
	entry, rt := []Entry{{Path: "/opt/⋯⋯"}}, Entry{Path: "/opt/a/run", Args: []string{"/opt/a/run"}, Exe: "/opt/a/run"}
	if !OpenPathMatches(entry, rt) || !OpenPathDenied(entry, rt) {
		t.Error("an open path does not honour ⋯⋯")
	}
	if ExecPathMatches(entry, rt) || ExecVectorMatches(entry, rt) || ExecPathDenied(entry, rt) || ExecVectorDenied(entry, rt) {
		t.Error("an exec path honours ⋯⋯")
	}
	if ProcessAdmitted([]string{"/opt/⋯⋯"}, "/opt/a/run") {
		t.Error("an executable of an open entry honours ⋯⋯")
	}
	if UnmatchablePath("/opt/⋯⋯") || UnmatchablePath("/opt/⋯⋯/x") || !UnmatchablePath("/opt/a⋯⋯b") {
		t.Error("UnmatchablePath judges an open path wrongly")
	}
	if !UnmatchableExecPath("/opt/⋯⋯") || UnmatchableExecPath("/opt/⋯/run") {
		t.Error("UnmatchableExecPath judges an exec path wrongly")
	}
}

func TestManyRunsStayFast(t *testing.T) {
	for _, wild := range []string{"⋯⋯/", "⋯⋯/a/", "*/⋯⋯/"} {
		if CompareDynamic("/"+strings.Repeat(wild, 20)+"z", "/"+strings.Repeat("a/", 200)+"b") {
			t.Fatal("matched")
		}
	}
}

func BenchmarkSegmentRun(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sink = CompareDynamic("/etc/nginx/⋯⋯/a.conf", "/etc/nginx/conf.d/x/a.conf")
	}
}
