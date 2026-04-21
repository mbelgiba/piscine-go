package piscine

func Atoi(s string) int {
	result := 0
	sign := 1
	i := 0

	// Handle empty string
	if len(s) == 0 {
		return 0
	}

	// Handle sign
	if s[0] == '+' {
		i++
	} else if s[0] == '-' {
		sign = -1
		i++
	}

	// Process digits
	for ; i < len(s); i++ {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return 0
		}
		digit := int(ch - '0')
		result = result*10 + digit
	}

	return result * sign
}
