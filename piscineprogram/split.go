package piscine

func Split(s, sep string) []string {
	if sep == "" {
		// Разделитель пустой — вернуть каждый символ отдельно
		result := make([]string, len(s))
		for i := 0; i < len(s); i++ {
			result[i] = s[i : i+1]
		}
		return result
	}

	var result []string
	start := 0
	for i := 0; i <= len(s)-len(sep); {
		if s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			i += len(sep)
			start = i
		} else {
			i++
		}
	}
	result = append(result, s[start:])
	return result
}
