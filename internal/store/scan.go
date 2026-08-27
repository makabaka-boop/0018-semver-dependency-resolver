package store

import "time"

// scanTimePtr returns a non-nil *time.Time from a nullable DATETIME column.
// The SQLite driver may return time.Time, a string, or nil.
func scanTimePtr(src interface{}) *time.Time {
	if src == nil {
		return nil
	}
	switch t := src.(type) {
	case time.Time:
		return &t
	case string:
		p, err := time.Parse(time.RFC3339Nano, t)
		if err != nil {
			return nil
		}
		return &p
	}
	return nil
}

// scanTime returns a time.Time from a non-null DATETIME column.
func scanTime(src interface{}) time.Time {
	if t := scanTimePtr(src); t != nil {
		return *t
	}
	return time.Time{}
}
