package main

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-12 11:19:34
 * @Description:
 你是产品经理，目前正在带领一个团队开发新的产品。不幸的是，你的产品的最新版本没有通过质量检测。由于每个版本都是基于之前的版本开发的，所以错误的版本之后的所有版本都是错的。

假设你有 n 个版本 [1, 2, ..., n]，你想找出导致之后所有版本出错的第一个错误的版本。

你可以通过调用 bool isBadVersion(version) 接口来判断版本号 version 是否在单元测试中出错。实现一个函数来查找第一个错误的版本。你应该尽量减少对调用 API 的次数。
*/

func isBadVersion(version int) bool {
	return version >= 3
}

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-12 11:30:53
 * @Description: 二分查找
 */
func firstBadVersion(n int) int {
	min := 0
	max := n
	for {
		mid := (min + max) / 2
		bad := isBadVersion(mid)
		if !bad { //不是错误版本
			min = mid                  //往后找
			if isBadVersion(mid + 1) { //下一个版本是错误版本
				return mid + 1
			}
		} else { //是错误版本
			max = mid                   //往前找
			if !isBadVersion(mid - 1) { //上一个版本不是错误版本
				return mid
			}
		}

	}

}
