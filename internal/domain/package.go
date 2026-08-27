package domain

import "time"

// Package represents a publishable component package.
type Package struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ValidPackageName reports whether name is a legal package name.
// Legal names are composed of lowercase letters, digits, '-', '_' and '.',
// and must not start or end with a separator.
func ValidPackageName(name string) bool {
	if name == "" || len(name) > 255 {
		return false
	}
	last := byte(0)
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' {
			if i == 0 && (c == '-' || c == '_' || c == '.') {
				return false
			}
			last = c
			continue
		}
		return false
	}
	if last == '-' || last == '_' || last == '.' {
		return false
	}
	return true
}
