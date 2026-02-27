package main

import "fmt"

func TestArray() {

	// 定义数组
	var array1 [5]float32

	// 初始化数组
	// var array2 = [5]float32{1.0, 2.0, 3.0, 4.0, 5.0}
	array2 := [5]float32{1.0, 2.0, 3.0, 4.0, 5.0}

	// 如果数组长度不确定，可以使用 ... 代替数组的长度，编译器会根据元素个数自行推断数组的长度：
	array3 := [...]bool{true, false, true}

	// 如果设置了数组的长度，我们还可以通过指定下标来初始化元素：
	array4 := [5]float32{1: 2, 3: 7, 4: 9}

	fmt.Println(array1, array2, array3, array4)

	// 多维数组
	// var array5 [5][5][5]int

	// 创建一个二维数组
	values := [][]int{}

	// 创建两个一维数组
	row1 := []int{1, 2, 5}
	row2 := []int{1, 2, 3, 4}

	// 追加到二维数组
	values = append(values, row1)
	values = append(values, row2)

	fmt.Println(values[1][3])

}
