package domain

// IsActive reports whether the version is in the active state.
func (v Version) IsActive() bool { return v.State == StateActive }

// IsYanked reports whether the version is in the yanked state.
func (v Version) IsYanked() bool { return v.State == StateYanked }
