package main

/**
 * @Author: DengLibin
 * @Date: Create in 2023-01-11 14:21:09
 * @Description: 225. 用队列实现栈
 请你仅使用两个队列实现一个后入先出（LIFO）的栈，并支持普通栈的全部四种操作（push、top、pop 和 empty）。

你只能使用队列的基本操作 —— 也就是 push to back、peek/pop from front、size 和 is empty 这些操作。
你所使用的语言也许不支持队列。 你可以使用 list （列表）或者 deque（双端队列）来模拟一个队列 , 只要是标准的队列操作即可。

实现 MyStack 类：

void push(int x) 将元素 x 压入栈顶。
int pop() 移除并返回栈顶元素。
int top() 返回栈顶元素。
boolean empty() 如果栈是空的，返回 true ；否则，返回 false 。
*/
type MyStack struct {
	List  []int
	Index int
}

func Constructor() MyStack {
	l := make([]int, 0)
	return MyStack{List: l, Index: -1}
}

func (stack *MyStack) Push(x int) {
	stack.Index++
	if stack.Index == len(stack.List) {
		stack.List = append(stack.List, x)
	} else {
		stack.List[stack.Index] = x
	}

}

func (stack *MyStack) Pop() int {

	v := stack.List[stack.Index]
	stack.Index--
	return v
}

func (stack *MyStack) Top() int {
	return stack.List[stack.Index]
}

func (stack *MyStack) Empty() bool {
	return stack.Index == -1
}
