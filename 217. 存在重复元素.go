package main

/**
* @Author: DengLibin
* @Date: Create in 2023-01-11 13:57:40
* @Description:给你一个整数数组 nums 。如果任一值在数组中出现 至少两次 ，
返回 true ；如果数组中每个元素互不相同，返回 false 。
*/

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-11 13:57:47
 * @Description: 是否存在重复元素
 */

func containsDuplicate(nums []int) bool {
	m := make(map[int]int)
	for _, v := range nums {
		if _, has := m[v]; has {
			return true
		}
		m[v] = 1
	}
	return false
}
