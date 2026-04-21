package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	base10 := 0
	baseFromLen := len(baseFrom)

	for i := 0; i < len(nbr); i++ {
		digit := 0
		for j := 0; j < baseFromLen; j++ {
			if nbr[i] == baseFrom[j] {
				digit = j
				break
			}
		}
		base10 = base10*baseFromLen + digit
	}

	if base10 == 0 {
		return string(baseTo[0])
	}

	baseToLen := len(baseTo)
	result := ""

	for base10 > 0 {
		remainder := base10 % baseToLen
		result = string(baseTo[remainder]) + result
		base10 /= baseToLen
	}

	return result
}
