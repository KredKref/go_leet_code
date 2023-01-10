package main

/*
  - @Author: DengLibin
  - @Date: Create in 2023-01-10 10:16:48
  - @Description:

罗马数字包含以下七种字符: I， V， X， L，C，D 和 M。
字符          数值
I             1
V             5
X             10
L             50
C             100
D             500
M             1000
通常情况下，罗马数字中小的数字在大的数字的右边。但也存在特例，例如 4 不写做 IIII，而是 IV。
数字 1 在数字 5 的左边，所表示的数等于大数 5 减小数 1 得到的数值 4 。
同样地，数字 9 表示为 IX。这个特殊的规则只适用于以下六种情况：

I 可以放在 V (5) 和 X (10) 的左边，来表示 4 和 9。
X 可以放在 L (50) 和 C (100) 的左边，来表示 40 和 90。
C 可以放在 D (500) 和 M (1000) 的左边，来表示 400 和 900。
*/

func romanToInt(s string) int {
	var m map[rune]int = make(map[rune]int)
	m['I'] = 1
	m['V'] = 5
	m['X'] = 10
	m['L'] = 50
	m['C'] = 100
	m['D'] = 500
	m['M'] = 1000

	var result int
	var arr []rune = []rune(s)
	l := len(arr)
	for i := 0; i < l; i++ {
		c := arr[i]
		v := m[c]
		if i < l-1 {
			nc := arr[i+1]
			//以下六种情况 变为负数
			if (c == 'I' && (nc == 'V' || nc == 'X')) ||
				(c == 'X' && (nc == 'L' || nc == 'C')) ||
				(c == 'C' && (nc == 'D' || nc == 'M')) {
				v = -v
			}

		}

		result += v
	}
	return result
}
