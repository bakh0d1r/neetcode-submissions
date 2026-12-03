func countSeniors(details []string) int {
    count:=0
    for i :=range details{
        age:=10*(details[i][11]-'0')+(details[i][12]-'0')
        if age>60{
            count++
        }
    }
    return count
}
