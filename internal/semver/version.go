package semver

import (
	"fmt"
	"strconv"
	"strings"
)

// Version is a parsed SemVer 2.0 version.
type Version struct {
	Major      int
	Minor      int
	Patch      int
	PreRelease string
	Build      string

	// original holds the normalized numeric string, e.g. "1.2.3".
	original string
}

// Parse parses a SemVer 2.0 version string.
func Parse(s string) (Version, error) {
	v := Version{}
	if s == "" {
		return v, fmt.Errorf("empty version")
	}

	core := s
	build := ""
	hasBuild := false
	if idx := strings.IndexByte(core, '+'); idx >= 0 {
		hasBuild = true
		build = core[idx+1:]
		core = core[:idx]
	}
	pre := ""
	hasPre := false
	if idx := strings.IndexByte(core, '-'); idx >= 0 {
		hasPre = true
		pre = core[idx+1:]
		core = core[:idx]
	}

	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return v, fmt.Errorf("invalid version %q: core must have major.minor.patch", s)
	}

	major, err := parseNumeric(parts[0])
	if err != nil {
		return v, fmt.Errorf("invalid major in %q: %w", s, err)
	}
	minor, err := parseNumeric(parts[1])
	if err != nil {
		return v, fmt.Errorf("invalid minor in %q: %w", s, err)
	}
	patch, err := parseNumeric(parts[2])
	if err != nil {
		return v, fmt.Errorf("invalid patch in %q: %w", s, err)
	}

	if hasPre {
		if pre == "" {
			return v, fmt.Errorf("invalid pre-release in %q: empty", s)
		}
		if err := validIdentifiers(pre); err != nil {
			return v, fmt.Errorf("invalid pre-release in %q: %w", s, err)
		}
	}
	if hasBuild {
		if build == "" {
			return v, fmt.Errorf("invalid build metadata in %q: empty", s)
		}
		if err := validIdentifiers(build); err != nil {
			return v, fmt.Errorf("invalid build metadata in %q: %w", s, err)
		}
	}

	v.Major = major
	v.Minor = minor
	v.Patch = patch
	v.PreRelease = pre
	v.Build = build
	v.original = fmt.Sprintf("%d.%d.%d", major, minor, patch)
	return v, nil
}

func parseNumeric(s string) (int, error) {
	if s == "" {
		return 0, fmt.Errorf("empty numeric component")
	}
	if len(s) > 1 && s[0] == '0' {
		return 0, fmt.Errorf("numeric component %q has leading zero", s)
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, fmt.Errorf("non-digit in numeric component %q", s)
		}
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func validIdentifiers(s string) error {
	idents := strings.Split(s, ".")
	for _, id := range idents {
		if id == "" {
			return fmt.Errorf("empty identifier")
		}
		if len(id) > 1 && id[0] == '0' && isNumeric(id) {
			return fmt.Errorf("numeric identifier %q has leading zero", id)
		}
		for i := 0; i < len(id); i++ {
			c := id[i]
			if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '-' {
				continue
			}
			return fmt.Errorf("invalid character %q in identifier %q", string(c), id)
		}
	}
	return nil
}

func isNumeric(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return len(s) > 0
}

// IsPreRelease reports whether the version has a pre-release component.
func (v Version) IsPreRelease() bool {
	return v.PreRelease != ""
}

// String returns the full normalized version string.
func (v Version) String() string {
	out := v.original
	if v.PreRelease != "" {
		out += "-" + v.PreRelease
	}
	if v.Build != "" {
		out += "+" + v.Build
	}
	return out
}
