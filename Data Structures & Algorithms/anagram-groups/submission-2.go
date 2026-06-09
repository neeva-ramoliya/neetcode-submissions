// import (
// 	// "slices"
// 	"fmt"
// )
func groupAnagrams(strs []string) [][]string {

	anagramMap := make(map[[26]int][]string)

	for _, s := range strs {
		var count [26]int
		for _, c := range s {
			count[c-'a']++
		}
		// fmt.Println(count)
		anagramMap[count] = append(anagramMap[count], s)
	}

	result := make([][]string, 0, len(anagramMap))

	for _, grp := range anagramMap {
		result = append(result, grp)
	}

	return result

	// anagramMap := make(map[string][]string)

	// for _, s := range strs {
	// 	sBts := []byte(s)
	// 	slices.Sort(sBts)
	// 	anagramMap[string(sBts)] = append(anagramMap[string(sBts)], s)
	// }

	// result := make([][]string, 0, len(anagramMap))

	// for _, grp := range anagramMap {
	// 	result = append(result, grp)
	// }

	return result
}
