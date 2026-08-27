package semver

// Matches reports whether version v satisfies constraint c.
func (c Constraint) Matches(v Version) bool {
	for _, set := range c.ors {
		if matchSet(set, v) {
			return true
		}
	}
	return false
}

func matchSet(set *clauseSet, v Version) bool {
	for _, cl := range set.clauses {
		if !matchClause(cl, v) {
			return false
		}
	}
	return true
}

func matchClause(cl clause, v Version) bool {
	if cl.isRange && !cl.upper.isZeroVersion() {
		return Compare(v, cl.lower) >= 0 && Compare(v, cl.upper) < 0
	}
	switch cl.op {
	case opAny:
		return true
	case opEq:
		return Compare(v, cl.version) == 0
	case opGt:
		return Compare(v, cl.version) > 0
	case opGte:
		return Compare(v, cl.version) >= 0
	case opLt:
		return Compare(v, cl.version) < 0
	case opLte:
		return Compare(v, cl.version) <= 0
	case opCaret:
		return Compare(v, cl.lower) >= 0 && Compare(v, cl.upper) < 0
	case opTilde:
		return Compare(v, cl.lower) >= 0 && Compare(v, cl.upper) < 0
	}
	return false
}

func (v Version) isZeroVersion() bool {
	return v.Major == 0 && v.Minor == 0 && v.Patch == 0 && v.PreRelease == ""
}

// String returns the original constraint string.
func (c Constraint) String() string {
	return c.raw
}
