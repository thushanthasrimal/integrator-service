package pagination

const DefaultLimit = 20
const MaxLimit = 100

// NormalizeLimit clamps page size.
func NormalizeLimit(limit int) int {
	if limit <= 0 {
		return DefaultLimit
	}
	if limit > MaxLimit {
		return MaxLimit
	}
	return limit
}
