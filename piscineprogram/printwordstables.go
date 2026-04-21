package piscine

func PrintWordsTables(a []string) {
	for _, word := range a {
		PrintStr(word)
		PrintStr("\n")
	}
}
