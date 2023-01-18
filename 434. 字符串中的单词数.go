package main

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-18 14:47:04
 * @Description:
 统计字符串中的单词个数，这里的单词指的是连续的不是空格的字符。

请注意，你可以假定字符串里不包括任何不可打印的字符。

示例:

输入: "Hello, my name is John"
输出: 5
解释: 这里的单词是指连续的不是空格的字符，所以 "Hello," 算作 1 个单词。
*/
/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-18 14:47:07
 * @Description:
 */
func countSegments(s string) int {
	if len(s) == 0 {
		return 0
	}
	var count int = 0
	var pre rune = rune(s[0])
	var now rune = pre
	if now != ' ' {
		count = 1
	}
	for _, c := range s {
		pre = now
		now = c
		if pre == ' ' && now != ' ' {
			count++
		}
	}

	return count
}
