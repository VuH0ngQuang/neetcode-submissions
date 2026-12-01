func hasDuplicate(nums []int) bool {
    found := make(map[int]struct{}, len(nums))

	for _, num := range nums {
		if _, ok := found[num]; ok {
			return true
		} else {
			found[num] = struct{}{}
		}
	}

	return false
}
