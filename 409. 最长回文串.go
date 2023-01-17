package main

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-17 16:53:39
 * @Description:
 给定一个包含大写字母和小写字母的字符串 s ，返回 通过这些字母构造成的 最长的回文串 。

在构造过程中，请注意 区分大小写 。比如 "Aa" 不能当做一个回文字符串。
示例 1:

输入:s = "abccccdd"
输出:7
解释:
我们可以构造的最长的回文串是"dccaccd", 它的长度是 7。
示例 2:

输入:s = "a"
输入:1
示例 3：

输入:s = "aaaaaccc"
输入:7
*/
/**
* @Author: DengLibin
* @Date: Create in 2023-01-17 16:53:42
* @Description: 思路 每个字符出现的次数都是偶数，全部都可以构造回文字符串，长度就是原字符串长度， 只有个一个字符出现次数是奇数，也可以全部构造回文字符串
有n个字符出现的次数都是奇数, 回文字符串最长就是 len(s) - (n-1)
*/
func longestPalindrome(s string) int {
	//字符->次数
	m := make(map[byte]uint32)
	for _, c := range s {
		b := byte(c)
		n, has := m[b]
		if has {
			m[b] = n + 1
		} else {
			m[b] = 1
		}
	}
	//奇数次有多少个字符
	var x int = 0
	for _, v := range m {
		if v%2 == 1 {
			x++
		}
	}
	//特殊 情况 没有奇数
	if x == 0 {
		return len(s)
	}
	return len(s) - (x - 1)
}
