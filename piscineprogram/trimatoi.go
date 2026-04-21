package piscine

func TrimAtoi(s string) int {
	sign := 1
	s1 := 0
	founDigit := false

	for _, ch := range s {
		if ch == '-' && !founDigit {
			sign = -1
		}
		if ch >= '0' && ch <= '9' {
			s1 = s1*10 + int(ch-'0')
			founDigit = true
		}
	}

	return s1 * sign
}
