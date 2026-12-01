func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	count := make(map[rune]int, len(s))

	for _, ch := range s {
		count[ch]++
	}

	for _, ch := range t {
		if _, ok := count[ch]; !ok {
			return false
		}

		count[ch]--
		if count[ch] == 0 {
			delete(count, ch)
		}
	}

	return true
}
