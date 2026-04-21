package piscine

func ConcatParams(args []string) string {
	if len(args) == 0 {
		return ""
	}

	resultLen := 0
	for _, word := range args {
		resultLen += len(word)
	}
	resultLen += len(args) - 1

	result := make([]byte, 0, resultLen)

	for i, word := range args {
		for j := 0; j < len(word); j++ {
			result = append(result, word[j])
		}
		if i < len(args)-1 {
			result = append(result, '\n')
		}
	}

	return string(result)
}
