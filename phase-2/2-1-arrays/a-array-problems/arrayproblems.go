package arrayproblems

import "slices"

// SecondLargestDistinct returns the second-largest distinct value in nums.
// Contract: decide and document what happens when fewer than two distinct values exist.
func SecondLargestDistinct(nums []int) (second int, ok bool) {

	first, second := nums[0], nums[0]

	for i := 1; i < len(nums); i++ {
		v := nums[i]

		if v > first {
			first, second = v, first
		} else if v != first && (first == second || v > second) {
			second = v
		}

	}

	return second, first != second
}

// MoveZeroes moves all zero values in nums to the end, preserving the relative
// order of the nonzero values. It modifies nums in place.
func MoveZeroes(nums []int) {
	pointer := 0

	for i, v := range nums {
		if v != 0 {
			nums[pointer], nums[i] = nums[i], nums[pointer]
			pointer++
		}
	}
}

// MergeSorted merges two non-decreasing sorted slices into a new non-decreasing
// sorted slice. It must not modify a or b.
func MergeSorted(a, b []int) []int {

	out := make([]int, 0, len(a)+len(b))

	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] < b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}

	out = append(out, a[i:]...)
	out = append(out, b[j:]...)

	return out

}

// RemoveDuplicatesSorted removes consecutive duplicate values from a sorted
// (non-decreasing) slice in place and returns the new logical length. The first
// returned-length elements of nums must be the unique values in order; contents
// beyond that length are unspecified.
func RemoveDuplicatesSorted(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	slices.Sort(nums)

	w := 1

	for i := 1; i < len(nums); i++ {

		if nums[i] != nums[w-1] {
			nums[w], nums[i] = nums[i], nums[w]
			w++
		}
	}

	return w
}
