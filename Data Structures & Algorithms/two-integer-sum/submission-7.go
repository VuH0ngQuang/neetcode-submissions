func twoSum(nums []int, target int) []int {
    pos := make(map[int]int, len(nums))

	for i, num := range nums {
		if val, ok := pos[target - num]; ok {
			return []int{val, i}
		}
		pos[num] = i
	} 

	return []int{0,0}
}
