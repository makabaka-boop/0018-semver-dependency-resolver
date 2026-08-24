package semver

import "testing"

func TestParseValid(t *testing.T) {
	cases := []struct {
		in    string
		major int
		minor int
		patch int
		pre   string
		build string
	}{
		{"1.2.3", 1, 2, 3, "", ""},
		{"0.0.0", 0, 0, 0, "", ""},
		{"1.2.3-alpha", 1, 2, 3, "alpha", ""},
		{"1.2.3-alpha.1", 1, 2, 3, "alpha.1", ""},
		{"1.2.3+build.5", 1, 2, 3, "", "build.5"},
		{"1.2.3-alpha.1+build.5", 1, 2, 3, "alpha.1", "build.5"},
	}
	for _, c := range cases {
		v, err := Parse(c.in)
		if err != nil {
			t.Errorf("Parse(%q) error: %v", c.in, err)
			continue
		}
		if v.Major != c.major || v.Minor != c.minor || v.Patch != c.patch || v.PreRelease != c.pre || v.Build != c.build {
			t.Errorf("Parse(%q) = %+v, want (%d,%d,%d,%q,%q)", c.in, v, c.major, c.minor, c.patch, c.pre, c.build)
		}
	}
}

func TestParseInvalid(t *testing.T) {
	bad := []string{"", "1", "1.2", "1.2.3.4", "a.b.c", "01.2.3", "1.02.3", "1.2.03", "1.2.-1", "1.2.3-", "1.2.3-01", "1.2.3+"}
	for _, s := range bad {
		if _, err := Parse(s); err == nil {
			t.Errorf("Parse(%q) expected error", s)
		}
	}
}

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.0.0", "1.0.1", -1},
		{"1.0.1", "1.0.0", 1},
		{"1.0.0", "1.0.0", 0},
		{"1.0.0-alpha", "1.0.0", -1},
		{"1.0.0", "1.0.0-alpha", 1},
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.2", -1},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0+build", "1.0.0", 0},
		{"2.0.0", "1.99.99", 1},
		{"1.0.0-rc.1", "1.0.0-rc.2", -1},
		{"1.0.0-alpha.10", "1.0.0-alpha.2", 1},
	}
	for _, c := range cases {
		a, _ := Parse(c.a)
		b, _ := Parse(c.b)
		if got := Compare(a, b); got != c.want {
			t.Errorf("Compare(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
