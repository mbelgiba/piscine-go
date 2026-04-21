package piscine

func SplitWhiteSpaces(s string) []string {
	var result []string
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n') {
			i++
		}
		start := i
		for i < len(s) && s[i] != ' ' && s[i] != '\t' && s[i] != '\n' {
			i++
		}
		if start < i {
			result = append(result, s[start:i])
		}
	}
	return result
}
