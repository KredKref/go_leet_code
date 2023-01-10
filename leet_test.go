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
