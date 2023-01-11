package main

import "math"

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-11 09:25:00
 * @Description:
 给你一个字符串 columnTitle ，表示 Excel 表格中的列名称。返回 该列名称对应的列序号 。

例如：

A -> 1
B -> 2
C -> 3
...
Z -> 26
AA -> 27
AB -> 28
...
*/
func titleToNumber(columnTitle string) int {
	var num int = 0
	len := len(columnTitle)
	for i, c := range columnTitle {
		num = num + int((byte(c)-65+1))*int(math.Pow(26, float64(len-i-1)))
	}
	return num
}
