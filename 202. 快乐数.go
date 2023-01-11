package main

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-11 10:46:01
 * @Description:
 编写一个算法来判断一个数 n 是不是快乐数。

「快乐数」 定义为：

对于一个正整数，每一次将该数替换为它每个位置上的数字的平方和。
然后重复这个过程直到这个数变为 1，也可能是 无限循环 但始终变不到 1。
如果这个过程 结果为 1，那么这个数就是快乐数。
如果 n 是 快乐数 就返回 true ；不是，则返回 false 。

示例 1：

输入：n = 19
输出：true
解释：
12 + 92 = 82
82 + 22 = 68
62 + 82 = 100
12 + 02 + 02 = 1
*/

func isHappy(n int) bool {
	m := make(map[int]int)

	for {
		n = getHappySum(n)
		if n == 1 {
			return true
		}
		_, ok := m[n]
		if ok { //重复了
			return false
		}
		m[n] = n

	}

}

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-11 10:47:11
 * @Description: 每位数的平方和
 */
func getHappySum(n int) int {
	sum := 0
	x := 0
	for n > 0 {
		x = n % 10
		sum += x * x
		n /= 10
	}

	return sum
}
