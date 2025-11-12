package searching

import (
	cp "q/comparator"
)

func BinarySearch[T any](arr []T, target T, descending bool, reverse bool, comparator cp.ComparatorFunc[T]) int {
	return 0
}

func BisectLeft[T any](arr []T, target T, comparator cp.ComparatorFunc[T]) int {
	low, high := 0, len(arr)-1
	for low <= high {
		mid := low + (high-low)/2
		result := comparator(arr[mid], target)

		if result == 0 {
			high = mid - 1
		} else if result < 0 {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	if low < len(arr) && comparator(arr[low], target) == 0 {
		return low
	}
	return -1
}

func BisectRight[T any](arr []T, target T, comparator cp.ComparatorFunc[T]) int {
	low, high := 0, len(arr)-1
	for low <= high {
		mid := low + (high-low)/2
		result := comparator(arr[mid], target)

		if result == 0 {
			low = mid + 1
		} else if result < 0 {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}

	if low > 0 && comparator(arr[high], target) == 0 {
		return high
	}
	return -1
}