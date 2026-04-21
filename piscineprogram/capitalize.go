package piscine

func Capitalize(s string) string {
	runes := []rune(s)
	isNewWord := true

	for i, r := range runes {
		if isAlphaNumeric(r) {
			if isNewWord {
				runes[i] = toUpper(r)
				isNewWord = false
			} else {
				runes[i] = toLower(r)
			}
		} else {
			isNewWord = true
		}
	}
	return string(runes)
}

func isAlphaNumeric(r rune) bool {
	return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
}

func toUpper(r rune) rune {
	if r >= 'a' && r <= 'z' {
		return r - 32
	}
	return r
}

func toLower(r rune) rune {
	if r >= 'A' && r <= 'Z' {
		return r + 32
	}
	return r
}
