class Solution {
    /**
     * @param {number[]} nums
     * @param {number} k
     * @return {number[]}
     */
    topKFrequent(nums, k) {
		const cntMap = {}

		for (let x of nums) {
			if (!cntMap[x]) {
				cntMap[x] = 0
			}
			cntMap[x]++
		}

		const buckets = new Array(nums.length +1).fill(0)

		for (const [k,v] of Object.entries(cntMap)) {
			if(!buckets[v]) {
				buckets[v] = []
			}
			buckets[v].push(k)
		}
		const result = []
		for (let i = buckets.length; i > 0; i--) {
			if (buckets[i]) {
				for (const val of buckets[i]) {
					result.push(val)
					if (result.length == k) {
						return result
					}
				}
			}
		}
		
	}

	

}

// console.log(new Solution().topKFrequent([1,2,2,3,3,3], 1))