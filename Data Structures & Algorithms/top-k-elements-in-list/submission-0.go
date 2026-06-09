func topKFrequent(nums []int, k int) []int {

	cntMap := make(map[int]int)

	for _, n := range nums {
		cntMap[n]++
		fmt.Println(cntMap)
	}
	fmt.Println(cntMap)
	
	bucket := make(map[int][]int, len(nums)+1)
	for value,count := range cntMap {
		bucket[count] = append(bucket[count], value)
	}

	fmt.Println(bucket)
	
	result := make([]int, 0, k)
	for freq := len(nums); freq > 0; freq-- {
		if elements, exists := bucket[freq]; exists {
			fmt.Println(elements)
			for _, num := range elements {
				result = append(result, num)
				if len(result) == k {
					return result
				}
			}
		}
	}
	
	return result
}
