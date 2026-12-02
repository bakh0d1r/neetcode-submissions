func findMaxLength(nums []int) int {
    n := len(nums)
    res, count := 0, 0
    diffIndex := make([]int, 2*n+1)
    for i := range diffIndex {
        diffIndex[i] = -2
    }
    diffIndex[n] = -1

    for i := 0; i < n; i++ {
        if nums[i] == 1 {
            count++
        } else {
            count--
        }
        if diffIndex[count+n] != -2 {
            res = max(res,i - diffIndex[count+n])
        } else {
            diffIndex[count+n] = i
        }
    }

    return res
}