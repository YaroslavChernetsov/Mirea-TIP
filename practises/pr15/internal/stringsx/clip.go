package stringsx

// Clip ограничивает число кодовых точек, не разрезая UTF-8.
func Clip(s string, limit int) string {
	if limit <= 0 {
		return ""
	}
	for i := range s {
		if limit == 0 {
			return s[:i]
		}
		limit--
	}
	return s
}
