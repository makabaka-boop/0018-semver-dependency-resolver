package semver

import "strings"

// Compare returns -1, 0 or 1 for a < b, a == b, a > b respectively.
// Build metadata is ignored per SemVer 2.0.
func Compare(a, b Version) int {
	if c := compareInt(a.Major, b.Major); c != 0 {
		return c
	}
	if c := compareInt(a.Minor, b.Minor); c != 0 {
		return c
	}
	if c := compareInt(a.Patch, b.Patch); c != 0 {
		return c
	}

	aPre := a.PreRelease == ""
	bPre := b.PreRelease == ""

	switch {
	case aPre && bPre:
		return 0
	case aPre && !bPre:
		return 1 // no pre-release > pre-release
	case !aPre && bPre:
		return -1
	default:
		return comparePreRelease(a.PreRelease, b.PreRelease)
	}
}

func compareInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

func comparePreRelease(a, b string) int {
	aParts := strings.Split(a, ".")
	bParts := strings.Split(b, ".")
	n := len(aParts)
	if len(bParts) < n {
		n = len(bParts)
	}
	for i := 0; i < n; i++ {
		ai, bi := aParts[i], bParts[i]
		aNum := isNumeric(ai)
		bNum := isNumeric(bi)
		switch {
		case aNum && bNum:
			if c := compareIntStr(ai, bi); c != 0 {
				return c
			}
		case aNum && !bNum:
			return -1 // numeric < alphanumeric
		case !aNum && bNum:
			return 1
		default:
			if ai < bi {
				return -1
			}
			if ai > bi {
				return 1
			}
		}
	}
	switch {
	case len(aParts) < len(bParts):
		return -1
	case len(aParts) > len(bParts):
		return 1
	default:
		return 0
	}
}

func compareIntStr(a, b string) int {
	// Strip nothing; numeric identifiers have no leading zeros and fit in small ints.
	la, lb := len(a), len(b)
	if la < lb {
		return -1
	}
	if la > lb {
		return 1
	}
	return strings.Compare(a, b)
}
