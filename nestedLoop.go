package main

import "fmt"

func GoNestedLoop() {

	// 嵌套循环
	var i, j int

	for i = 2; i < 100; i++ {

		for j = 2; j <= (i / j); j++ {
			if i%j == 0 {
				break // 如果发现因子，则不是素数
			}
		}

		if j > (i / j) {
			fmt.Printf("%d  是素数\n", i)
		}
	}

	// 在多重循环中，可以用标号 label 标出想 break 的循环
	fmt.Println("---- break label ----")
re:
	for i := 1; i <= 3; i++ {
		fmt.Printf("i: %d\n", i)
		for i2 := 11; i2 <= 13; i2++ {
			fmt.Printf("i2: %d\n", i2)
			break re
		}
	}

	fmt.Println("---- continue ----")
	/* 定义局部变量 */
	a := 10

	/* for 循环 */
	for a < 20 {
		if a == 15 {
			/* 跳过此次循环 */
			a = a + 1
			continue
		}
		fmt.Printf("a 的值为 : %d\n", a)
		a++
	}

	var b = 10

LOOP:
	for b < 20 {
		if b == 15 {
			/* 跳过迭代 */
			b = b + 1
			goto LOOP
		}
		fmt.Printf("b的值为 : %d\n", b)
		b++
	}
}
