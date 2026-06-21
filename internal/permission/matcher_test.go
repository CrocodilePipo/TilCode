package permission

import "testing"

func TestMatcherKinds(t *testing.T) {
	cases := []struct {
		name    string
		pattern string
		hit     string
		miss    string
	}{
		{name: "exact", pattern: "=git status", hit: "git status", miss: "git status -s"},
		{name: "glob", pattern: "git *", hit: "git status", miss: "npm test"},
		{name: "regex", pattern: "~^npm (install|test)$", hit: "npm test", miss: "npm run dev"},
		{name: "not regex", pattern: "!~^rm", hit: "ls -lh", miss: "rm -rf ."},
		{name: "nested not exact", pattern: "!!=go test", hit: "go test", miss: "go vet"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			matcher, err := CompileMatcher(tc.pattern)
			if err != nil {
				t.Fatal(err)
			}
			if !matcher.Match(tc.hit) {
				t.Fatalf("%s should match %q", tc.pattern, tc.hit)
			}
			if matcher.Match(tc.miss) {
				t.Fatalf("%s should not match %q", tc.pattern, tc.miss)
			}
		})
	}
}

func TestMatcherRegexCompileError(t *testing.T) {
	if _, err := CompileMatcher("~["); err == nil {
		t.Fatal("expected regex compile error")
	}
}
