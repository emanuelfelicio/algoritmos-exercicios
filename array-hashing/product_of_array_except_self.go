package algoritmosexercicios

func productExceptSelf(nums []int) []int {
	// restrições O(N) time e O(1) space
	n := len(nums)
	result := make([]int, n)

	// Calcula os prefix products
	prefix := 1

	for i := range n {
		result[i] = prefix
		prefix *= nums[i]
	}

	// Calcula os suffix products e combina
	suffix := 1

	for i := n - 1; i >= 0; i-- {
		result[i] *= suffix
		suffix *= nums[i]
	}

	return result
}
