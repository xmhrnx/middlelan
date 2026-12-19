package localize

func NonEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
