package semver

import (
	"fmt"
	"strings"
)

// Constraint is a parsed version range. Multiple OR groups are separated by "||".
type Constraint struct {
	raw      string
	ors      []*clauseSet
	original string
}

type clauseSet struct {
	clauses []clause
}

type op int

const (
	opAny op = iota
	opEq
	opGt
	opGte
	opLt
	opLte
	opCaret
	opTilde
)

type clause struct {
	op      op
	version Version
	lower   Version
	upper   Version
	// interval mode used for caret/tilde and hyphen ranges
	isRange bool
}

// ParseConstraint parses a version range expression.
func ParseConstraint(s string) (Constraint, error) {
	c := Constraint{raw: s, original: s}
	s = strings.TrimSpace(s)
	if s == "" || s == "*" || s == "x" || s == "X" {
		c.ors = []*clauseSet{{clauses: []clause{{op: opAny}}}}
		return c, nil
	}

	for _, orPart := range strings.Split(s, "||") {
		orPart = strings.TrimSpace(orPart)
		if orPart == "" {
			return c, fmt.Errorf("empty OR group in constraint %q", s)
		}
		set := &clauseSet{}
		parts := splitSpace(orPart)
		for _, tok := range parts {
			cls, err := parseClause(tok)
			if err != nil {
				return c, err
			}
			set.clauses = append(set.clauses, cls)
		}
		if len(set.clauses) == 0 {
			continue
		}
		c.ors = append(c.ors, set)
	}
	if len(c.ors) == 0 {
		return c, fmt.Errorf("empty constraint %q", s)
	}
	return c, nil
}

func splitSpace(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool {
		return r == ' ' || r == '\t'
	})
}

func parseClause(tok string) (clause, error) {
	t := strings.TrimSpace(tok)
	if t == "" {
		return clause{}, fmt.Errorf("empty token in constraint")
	}
	if t == "*" || t == "x" || t == "X" {
		return clause{op: opAny}, nil
	}

	// Hyphen range: 1.2.3 - 2.3.4
	if idx := hyphenIndex(t); idx > 0 {
		lo := strings.TrimSpace(t[:idx])
		hi := strings.TrimSpace(t[idx+1:])
		lv, err := Parse(lo)
		if err != nil {
			return clause{}, fmt.Errorf("invalid hyphen range in %q: %w", tok, err)
		}
		hv, err := Parse(hi)
		if err != nil {
			return clause{}, fmt.Errorf("invalid hyphen range in %q: %w", tok, err)
		}
		return clause{isRange: true, lower: lv, upper: hv, op: opEq}, nil
	}

	// Wildcard: 1.x, 1.2.x, 1.2.*
	if strings.ContainsAny(t, "xX*") {
		return parseWildcard(t)
	}

	operators := []struct {
		prefix string
		op     op
	}{
		{">=", opGte}, {"<=", opLte}, {"^", opCaret}, {"~", opTilde},
		{">", opGt}, {"<", opLt}, {"=", opEq},
	}
	for _, o := range operators {
		if strings.HasPrefix(t, o.prefix) {
			rest := strings.TrimSpace(t[len(o.prefix):])
			v, err := Parse(rest)
			if err != nil {
				return clause{}, fmt.Errorf("invalid version in %q: %w", tok, err)
			}
			cl := clause{op: o.op, version: v}
			if o.op == opCaret || o.op == opTilde {
				cl.isRange = true
				cl.lower = v
				cl.upper = rangeUpper(v, o.op)
			}
			return cl, nil
		}
	}

	v, err := Parse(t)
	if err != nil {
		return clause{}, fmt.Errorf("invalid constraint %q: %w", tok, err)
	}
	return clause{op: opEq, version: v}, nil
}

func hyphenIndex(s string) int {
	inSpace := false
	for i, r := range s {
		if r == ' ' || r == '\t' {
			inSpace = true
			continue
		}
		if r == '-' && inSpace {
			return i
		}
	}
	return -1
}

func parseWildcard(t string) (clause, error) {
	trimmed := strings.TrimRight(t, "xX*")
	trimmed = strings.TrimSuffix(trimmed, ".")
	parts := strings.Split(trimmed, ".")
	// Determine how many numeric components are present.
	nums := []int{}
	for _, p := range parts {
		if p == "" {
			continue
		}
		n, err := parseIntPart(p)
		if err != nil {
			return clause{}, fmt.Errorf("invalid wildcard %q: %w", t, err)
		}
		nums = append(nums, n)
	}
	var lower, upper Version
	switch len(nums) {
	case 0:
		return clause{op: opAny}, nil
	case 1:
		lower = Version{Major: nums[0]}
		upper = Version{Major: nums[0] + 1}
	case 2:
		lower = Version{Major: nums[0], Minor: nums[1]}
		upper = Version{Major: nums[0], Minor: nums[1] + 1}
	case 3:
		lower = Version{Major: nums[0], Minor: nums[1], Patch: nums[2]}
		upper = Version{Major: nums[0], Minor: nums[1], Patch: nums[2] + 1}
	default:
		return clause{}, fmt.Errorf("invalid wildcard %q", t)
	}
	return clause{isRange: true, lower: lower, upper: upper, op: opEq}, nil
}

func parseIntPart(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty numeric part")
	}
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("non-digit %q", s)
		}
		n = n*10 + int(s[i]-'0')
	}
	return n, nil
}

func rangeUpper(v Version, o op) Version {
	// returns exclusive upper bound
	switch o {
	case opCaret:
		if v.Major > 0 {
			return Version{Major: v.Major + 1}
		}
		if v.Minor > 0 {
			return Version{Major: 0, Minor: v.Minor + 1}
		}
		return Version{Major: 0, Minor: 0, Patch: v.Patch + 1}
	default: // tilde
		return Version{Major: v.Major, Minor: v.Minor + 1}
	}
}
