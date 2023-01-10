/*
*
  - @Author: DengLibin
  - @Date: Create in 2023-01-10 09:18:26
  - @Description:

给定一个整数数组 nums 和一个整数目标值 target，请你在该数组中找出 和为目标值 target  的那 两个 整数，
并返回它们的数组下标。

你可以假设每种输入只会对应一个答案。但是，数组中同一个元素在答案里不能重复出现。

你可以按任意顺序返回答案。
*/
package main

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-10 09:19:36
 * @Description: 两数之和
 * 思路： 将数组转为map，key为元素值，value为下标 单循环 时间复杂度O(n)
 */
func twoSum(nums []int, target int) []int {
	var m map[int]int = make(map[int]int, len(nums))
	for i, num := range nums {
		m[num] = i
	}

	for i, num := range nums {
		// num + x = target => x = target - num
		x := target - num

		v, ok := m[x]
		// 下标不能相同
		if ok && i != v {
			return []int{i, v}
		}
	}
	return nil
}
