func scoreOfString(s string) int {
    sum:=0
    for i:=1;i<len(s);i++{
        l1:=int(s[i-1])
        l2:=int(s[i])
        sum+=max(l1,l2)- min(l1,l2)
    }
    return sum
}