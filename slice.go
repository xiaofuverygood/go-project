package main

import "fmt"

/*
	Go 语言切片是对数组的抽象。
	Go 数组的长度不可改变，在特定场景中这样的集合就不太适用，Go 中提供了一种灵活，功能强悍的内置类型切片("动态数组")，
	与数组相比切片的长度是不固定的，可以追加元素，在追加时可能使切片的容量增大。
*/

func TestSlice() {

	// 初始化切片
	// s := []int{1, 2, 3}

	arr := [4]int{1, 2, 3, 4} // 定义并初始化一个长度为 4 的数组

	/*
		初始化切片 s，是数组 arr 的引用。
		s := arr[startIndex:endIndex]
		将 arr 中从下标 startIndex 到 endIndex-1 下的元素创建为一个新的切片。
		默认 endIndex 时将表示一直到arr的最后一个元素。
		默认 startIndex 时将表示从 arr 的第一个元素开始。
	*/
	s := arr[:]

	for i := range s {
		fmt.Println(i)
	}

	/*
		通过内置函数 make() 初始化切片s，[]int 标识为其元素类型为 int 的切片。
		len() 和 cap() 函数
		切片是可索引的，并且可以由 len() 方法获取长度。
		切片提供了计算容量的方法 cap() 可以测量切片最长可以达到多少。
	*/
	s1 := make([]int, 3, 5)
	fmt.Printf("len=%d cap=%d slice=%v\n", len(s1), cap(s1), s)

	/*
		append() 和 copy() 函数
		如果想增加切片的容量，我们必须创建一个新的更大的切片并把原分片的内容都拷贝过来。
		下面的代码描述了从拷贝切片的 copy 方法和向切片追加新元素的 append 方法。
	*/
	var numbers []int
	printSlice(numbers)

	/* 允许追加空切片 */
	numbers = append(numbers, 0)
	printSlice(numbers)

	/* 向切片添加一个元素 */
	numbers = append(numbers, 1)
	printSlice(numbers)

	/* 同时添加多个元素 */
	numbers = append(numbers, 2, 3, 4)
	printSlice(numbers)

	/* 创建切片 numbers1 是之前切片的两倍容量*/
	numbers1 := make([]int, len(numbers), (cap(numbers))*2)

	/* 拷贝 numbers 的内容到 numbers1 */
	copy(numbers1, numbers)
	printSlice(numbers1)
}

func printSlice(x []int) {
	fmt.Printf("len=%d cap=%d slice=%v\n", len(x), cap(x), x)

}
