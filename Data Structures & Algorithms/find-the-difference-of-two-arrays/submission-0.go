func findDifference(nums1 []int, nums2 []int) [][]int {
	arr := make([][]int, 2, 2)
	i1 := len(nums1) - 1
	i2 := len(nums2) - 1
	set1 := make(map[int]struct{}, len(nums1))
	set2 := make(map[int]struct{}, len(nums2))
	for i1 >= 0 || i2 >= 0 {
		if i1 >= 0 {
			set1[nums1[i1]] = struct{}{}
			i1--
		}
		if i2 >= 0 {
			set2[nums2[i2]] = struct{}{}
			i2--
		}
	}
	for k := range set1 {
		_, ok := set2[k]
		if !ok {
			arr[0]=append(arr[0],k)
		}
	}
	for k := range set2 {
		_, ok := set1[k]
		if !ok {
			arr[1]=append(arr[1],k)
		}
	}
	return arr
}
