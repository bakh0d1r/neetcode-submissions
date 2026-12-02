func sortPeople(names []string, heights []int) []string {
    type pair struct {
        height int
        name   string
    }

    arr := make([]pair, len(names))
    for i := range names {
        arr[i] = pair{heights[i], names[i]}
    }

    sort.Slice(arr, func(i, j int) bool {
        return arr[i].height > arr[j].height
    })

    res := make([]string, len(names))
    for i, p := range arr {
        res[i] = p.name
    }

    return res
}