func groupAnagrams(strs []string) [][]string {
	res := make(map[[26]int][]string)

	for _, str := range strs {
		var key [26]int
		for _, k := range str {
			key[k - 'a']++
		}

		res[key] = append(res[key], str)
	}

	var result [][]string

	for _, group := range res {
		result = append(result, group)
	}

	return result
}
