package main

import (
	"fmt"
	"math"
)

func main() {
	f := 3.14
	fmt.Println(math.Abs(f))     //取绝对值
	fmt.Println(math.Ceil(2.1))  // 向上取整
	fmt.Println(math.Floor(2.9)) // 向下取整
	fmt.Println(math.Round(2.5)) // 四舍五入
	fmt.Println(math.Max(1.1, 2.2))
	fmt.Println(math.Pow(2, 3))
	fmt.Println(math.Sqrt(16))
}
