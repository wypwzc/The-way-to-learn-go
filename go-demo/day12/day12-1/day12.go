package main

import "fmt"

func main() {

	a, b := 60, 13

	// 位运算符
	fmt.Printf("a & b = %d\n", a&b)   // 按位与
	fmt.Printf("a | b = %d\n", a|b)   // 按位或
	fmt.Printf("a ^ b = %d\n", a^b)   // 按位异或
	fmt.Printf("a &^ b = %d\n", a&^b) // 按位清除
	fmt.Printf("a << 2 = %d\n", a<<2) // 左移
	fmt.Printf("a >> 2 = %d\n", a>>2) // 右移
}
