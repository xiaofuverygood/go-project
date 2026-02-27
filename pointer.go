package main

import "fmt"

func TestPointer() {

	// a := 10
	// fmt.Printf("变量的地址: %x\n", &a)

	/*
		一个指针变量指向了一个值的内存地址。
		在指针类型前面加上 * 号（前缀）来获取指针所指向的内容。
		类似于变量和常量，在使用指针前你需要声明指针。指针声明格式如下：
		var p1 *int
		var p2 *float32
	*/
	val := 12
	var ip *int
	ip = &val

	fmt.Printf("value的内存地址是: %x\n", &val)
	fmt.Printf("ip变量存储的指针地址是: %x\n", ip)
	fmt.Printf("ip变量存储的指针内容是: %d\n", *ip)

	/*
		Go 空指针
		当一个指针被定义后没有分配到任何变量时，它的值为 nil。
		nil 指针也称为空指针。
		nil在概念上和其它语言的null、None、nil、NULL一样，都指代零值或空值。
		一个指针变量通常缩写为 ptr。
	*/

	/* 指向指针的指针变量 */
	// var ptr **int
	var a int
	var ptr *int
	var pptr **int

	a = 3000

	/* 指针 ptr 地址 */
	ptr = &a

	/* 指向指针 ptr 地址 */
	pptr = &ptr

	/* 获取 pptr 的值 */
	fmt.Printf("变量 a = %d\n", a)
	fmt.Printf("指针变量 *ptr = %d\n", *ptr)
	fmt.Printf("指向指针的指针变量 **pptr = %d\n", **pptr)
}
