func isSubsequence(s string, t string) bool {
    lns:=len(s)
    lnt:=len(t)
    if lns > lnt {
        return false
    }
    i,j:=0,0
    for i < lnt && j < lns  {
        if s[j] == t[i] {
            j++
        }
        i++
    } 
    return j == lns
}