package main

import (
	"fmt"
	"testing"
)

func TestChar(t *testing.T) {
	fmt.Println(int(byte('A'))) //65
	fmt.Println(int(byte('Z'))) //90
}
func Test1_twoSum(t *testing.T) {
	result := twoSum([]int{3, 2, 4}, 6)
	fmt.Println(result)
}

func Test9_isPalindrome(t *testing.T) {
	r := isPalindrome(1221)
	fmt.Println(r)
}

func Test13_romanToInt(t *testing.T) {
	r := romanToInt("MCMXCIV")
	fmt.Println(r)
}
func Test14_longestCommonPrefix(t *testing.T) {
	r := longestCommonPrefix([]string{"flawer2", "flawer", "flawer", "flawer"})
	fmt.Println(r)
}
func Test20_isValid(t *testing.T) {
	r := isValid("()()()[{()()}]") // [()[]]
	fmt.Println(r)
}
func Test26_removeDuplicatesd(t *testing.T) {
	arr := []int{1, 1, 2, 2, 3, 5, 6, 6, 7}
	r := removeDuplicates2(arr)
	fmt.Println(r, arr)
}
func Test108_sortedArrayToBST(t *testing.T) {
	arr := []int{-10, -3, 0, 5, 9}
	r := sortedArrayToBST(arr)
	fmt.Println(r, arr)
}
func Test119_getRow(t *testing.T) {

	r := getRow(4)
	fmt.Println(r)
	r = getRow(5)
	fmt.Println(r)
}
func Test145_postorderTraversal(t *testing.T) {

}

func Test168_convertToTitle(t *testing.T) {
	r := convertToTitle(27)
	fmt.Println(r)
}
func Test171_titleToNumber(t *testing.T) {
	r := titleToNumber("AB")
	fmt.Println(r)
}
func Test190_reverseBits(t *testing.T) {
	r := reverseBits(0b_11111111111111111111111111111101)
	fmt.Println(r)
}
func Test202_isHappy(t *testing.T) {
	r := isHappy(116)
	fmt.Println(r)
}

func Test225_MyStatck(t *testing.T) {
	stack := Constructor()
	stack.Push(1)
	v := stack.Pop()
	fmt.Println(v)

	stack.Push(2)
	v = stack.Top()

	fmt.Println(v)
}
func Test232_MyQueue(t *testing.T) {
	queue := ConstructorQueue()
	queue.Push(1)
	queue.Push(2)
	queue.Push(3)
	queue.Push(4)
	v := queue.Pop()
	fmt.Println(v)
	queue.Push(5)
	v = queue.Pop()
	fmt.Println(v)
	v = queue.Pop()
	fmt.Println(v)
	v = queue.Pop()
	fmt.Println(v)
	v = queue.Pop()
	fmt.Println(v)
}

func Test257_binaryTreePaths(t *testing.T) {
	root := TreeNode{Val: 1}
	n1 := TreeNode{Val: 2}
	n2 := TreeNode{Val: 3}
	n3 := TreeNode{Val: 5}
	root.Left = &n1
	root.Right = &n2
	n1.Right = &n3
	paths := binaryTreePaths(&root)
	fmt.Println(paths)
}

func Test268_missingNumber2(t *testing.T) {
	missingNumber2([]int{9, 6, 4, 2, 3, 5, 7, 0, 1})
}
func Test278_firstBadVersion(t *testing.T) {
	r := firstBadVersion(3)
	fmt.Println(r)
}

func Test283_moveZeroes(t *testing.T) {
	arr := []int{-58305, -22022, 0, 0, 0, 0, 0, -76070, 42820, 48119, 0, 95708, -91393, 60044, 0, -34562, 0, -88974}
	moveZeroes(arr)
	fmt.Println(arr)
}
func Test290_wordPattern(t *testing.T) {
	r := wordPattern("abca", "dog cat fish dog")

	fmt.Println(r)
}
func Test345_reverseVowels(t *testing.T) {
	r := reverseVowels("leetcode")

	fmt.Println(r)
}
func Test374_guessNumber(t *testing.T) {
	r := guessNumber(100)

	fmt.Println(r)
}
func Test383_canConstruct(t *testing.T) {
	r := canConstruct("", "")

	fmt.Println(r)
}

func Test387_firstUniqChar(t *testing.T) {
	r := firstUniqChar("aabb")

	fmt.Println(r)
}
func Test392_isSubsequence(t *testing.T) {
	r := isSubsequence("aaaaaa", "bbaaaa")

	fmt.Println(r)
}
func Test401_readBinaryWatch(t *testing.T) {
	r := readBinaryWatch(8)

	fmt.Println(r)
}

func Test_Dfs(t *testing.T) {
	arr := make([]string, 0)
	dfs(0, 0, 1, "", &arr)
	for _, s := range arr {
		fmt.Println(s)
	}
}

func Test_dfsNum(t *testing.T) {
	arr := make([]string, 0)
	dfsNum(0, 0, 1, "", &arr)
	for _, s := range arr {
		fmt.Println(s)
	}
}
func Test_234(t *testing.T) {
	fmt.Printf("%b\n", 1^0x_FF_FF_FF_FF) //1111 1111 1111 1111 1111 1111 1111 1110
	fmt.Printf("%d\n", 1^0x_FF_FF_FF_FF)
	fmt.Printf("%d\n", uint32(0x_FF_FF_FF_FF))
	var x int32 = -1
	fmt.Printf("%d\n", uint32(x))
	fmt.Printf("%b", -34)
}
func Test_toHex(t *testing.T) {
	r := toHex(-1)
	fmt.Println(r)
}
func Test_thirdMax(t *testing.T) {
	r := thirdMax([]int{1, 2, -2147483648})
	fmt.Println(r)
}
func Test_addStrings(t *testing.T) {
	r := addStrings("9", "9")
	fmt.Println(r)
}
func Test_countSegments(t *testing.T) {
	r := countSegments("   Hello, my name is John    ")
	fmt.Println(r)
}
func Test_findContentChildren(t *testing.T) {
	r := findContentChildren([]int{10, 9, 8, 7}, []int{5, 6, 7, 8})
	fmt.Println(r)
}
