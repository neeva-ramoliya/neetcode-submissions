class Solution {
    /**
     * @param {string[]} strs
     * @return {string[][]}
     */
    groupAnagrams(strs) {
		const anagramMap = {};

		for (let  s of strs) {
	
			// let count = new Array(26).fill(0)
			// for (let c of s) {
			// 	let index = c.charCodeAt(0) - 97
			// 	count[index]++
			// }
			
			// const countStr = count.join('')

			const countStr = s.split('').sort().join('')

			if(!anagramMap[countStr]) {
				anagramMap[countStr] = []
			}

			anagramMap[countStr].push(s)
		}
		return Object.values(anagramMap)
	}
	
}
