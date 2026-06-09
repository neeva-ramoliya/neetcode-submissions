
func hasDuplicate(nums []int) bool {
    numSet := make(map[int]struct{})

    for _, n := range nums {
        if _, exist := numSet[n]; exist {
            return true
        } else {
            numSet[n] = struct{}{}
        }
    }
    return false
}