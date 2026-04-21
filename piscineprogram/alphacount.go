package piscine

func AlphaCount(s string) int {
	count := 0
	for _, c := range s {
		// Проверяем, является ли символ буквой латинского алфавита
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			count++
		}
	}
	return count
}
