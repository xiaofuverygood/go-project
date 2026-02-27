package main

import (
	"fmt"
)

func CalculationMethod() {

	/*
		优先级	运算符
		5	* / % << >> & &^
		4	+ - | ^
		3	== != < <= > >=
		2	&&
		1	||
	*/

	var a int = 4
	var b int32
	var c float32
	var ptr *int

	// %T 是一种格式化输出占位符，用于输出一个值的类型信息。它会将该值的类型以字符串的形式输出
	fmt.Printf("第 1 行 - a 变量类型为 = %T \n", a)
	fmt.Printf("第 2 行 - b 变量类型为 = %T \n", b)
	fmt.Printf("第 3 行 - c 变量类型为 = %T \n", c)

	// & 和 * 运算符实例
	ptr = &a // ptr 包含了 a 变量的地址

	fmt.Println(ptr)

	fmt.Printf("a 的值为  %d \n", a)
	fmt.Printf("*ptr 为 %d \n", *ptr)

	fmt.Println()
}
