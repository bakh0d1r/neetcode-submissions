/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func tree2str(root *TreeNode) string {
	var sb strings.Builder

	var dfs func(node *TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}

		sb.WriteString(strconv.Itoa(node.Val))

		if node.Left == nil && node.Right == nil {
			return
		}

		sb.WriteByte('(')
		dfs(node.Left)
		sb.WriteByte(')')

		if node.Right != nil {
			sb.WriteByte('(')
			dfs(node.Right)
			sb.WriteByte(')')
		}
	}

	dfs(root)
	return sb.String()
}