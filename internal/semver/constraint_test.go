package semver

import "testing"

func mustV(s string) Version {
	v, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return v
}

func TestConstraintMatch(t *testing.T) {
	cases := []struct {
		constraint string
		version    string
		want       bool
	}{
		{"^1.2.3", "1.2.3", true},
		{"^1.2.3", "1.9.0", true},
		{"^1.2.3", "2.0.0", false},
		{"^0.2.3", "0.2.9", true},
		{"^0.2.3", "0.3.0", false},
		{"^0.0.3", "0.0.3", true},
		{"^0.0.3", "0.0.4", false},
		{"~1.2.3", "1.2.9", true},
		{"~1.2.3", "1.3.0", false},
		{">=1.0.0", "1.0.0", true},
		{">=1.0.0", "0.9.0", false},
		{">1.0.0", "1.0.0", false},
		{">1.0.0", "1.0.1", true},
		{"<2.0.0", "1.9.9", true},
		{"<2.0.0", "2.0.0", false},
		{"<=2.0.0", "2.0.0", true},
		{"=1.2.3", "1.2.3", true},
		{"=1.2.3", "1.2.4", false},
		{"1.2.3", "1.2.3", true},
		{"1.x", "1.5.0", true},
		{"1.x", "2.0.0", false},
		{"1.2.x", "1.2.9", true},
		{"1.2.x", "1.3.0", false},
		{"*", "9.9.9", true},
		{"", "0.0.1", true},
		{">=1.0.0 <2.0.0", "1.5.0", true},
		{">=1.0.0 <2.0.0", "2.0.0", false},
		{"^1.0.0 || ^2.0.0", "2.5.0", true},
		{"^1.0.0 || ^2.0.0", "3.0.0", false},
	}
	for _, c := range cases {
		cc, err := ParseConstraint(c.constraint)
		if err != nil {
			t.Errorf("ParseConstraint(%q) error: %v", c.constraint, err)
			continue
		}
		v := mustV(c.version)
		if got := cc.Matches(v); got != c.want {
			t.Errorf("constraint %q matches %q = %v, want %v", c.constraint, c.version, got, c.want)
		}
	}
}

func TestParseConstraintInvalid(t *testing.T) {
	bad := []string{"^", ">=", "<", "1.2.3.4", "banana", "1.2.3 -"}
	for _, s := range bad {
		if _, err := ParseConstraint(s); err == nil {
			t.Errorf("ParseConstraint(%q) expected error", s)
		}
	}
}
