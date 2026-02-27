package main

import (
	"fmt"
	"time"
)

func ConditionMethod() {

	num := 20

	// if 表达式不用加括号
	if num == 20 {
		fmt.Println("num等于20", num)
	} else {
		fmt.Println("num不等于20", num)
	}

	score := 50

	// switch 语句不需要加 break
	switch score {
	case 90:
		fmt.Println("优秀")
	case 80:
		fmt.Println("良好")
	// switch 支持多条件匹配
	case 70, 60:
		fmt.Println("及格")
	default:
		fmt.Println("不及格")
	}

	var x interface{}

	// type-switch 来判断某个 interface 变量中实际存储的变量类型
	switch i := x.(type) {
	case nil:
		fmt.Printf(" x 的类型 :%T", i)
	case int:
		fmt.Printf("x 是 int 型")
	case float64:
		fmt.Printf("x 是 float64 型")
	case func(int) float64:
		fmt.Printf("x 是 func(int) 型")
	case bool, string:
		fmt.Printf("x 是 bool 或 string 型")
	default:
		fmt.Printf("未知型")
	}
}

func Select() {
	/*
		select

		每个 case 都必须是一个通道
		所有 channel 表达式都会被求值
		所有被发送的表达式都会被求值
		如果任意某个通道可以进行，它就执行，其他被忽略。
		如果有多个 case 都可以运行，select 会随机公平地选出一个执行，其他不会执行。
		否则：
			如果有 default 子句，则执行该语句。
			如果没有 default 子句，select 将阻塞，直到某个通道可以运行；Go 不会重新对 channel 或值进行求值。
	*/

	// 创建两个无缓冲通道	无缓冲通道的容量为 0，因此它只能用于同步通信
	c1 := make(chan string)
	c2 := make(chan string)

	/*
		goroutine 是在后台异步运行
		如果需要等待这些 goroutine 执行完成后再继续执行主程序，可以使用通道阻塞等待的方式
		当向无缓冲通道发送数据时，发送者会阻塞，直到接收者从通道中接收了这个数据。类似地，当从无缓冲通道接收数据时，接收者会阻塞，直到发送者向通道中发送了这个数据
	*/

	// 创建了两个新的 goroutine
	go func() {
		time.Sleep(1 * time.Second)
		c1 <- "one"
	}()
	go func() {
		time.Sleep(2 * time.Second)
		c2 <- "two"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-c1:
			fmt.Println("received", msg1)
		case msg2 := <-c2:
			fmt.Println("received", msg2)
		}
	}
}

func FallthroughSwitch() {

	/*
		fallthrough	不会判断下一条case条件，直接为true
	*/
	switch {
	case false:
		fmt.Println("1、case 条件语句为 false")
		fallthrough
	case true:
		fmt.Println("2、case 条件语句为 true")
		fallthrough
	default:
		fmt.Println("3、case 条件语句为 默认")
	}
}
