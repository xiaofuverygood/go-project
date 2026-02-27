package main

/*// 例子1 ----------------------------------------------------------
func Producer(header string, channel chan<- string) {
	// 无限循环，不停的生产数据
	for i := 0; i < 3; i++ {
		//每隔1秒钟将随机数和字符串格式化为字符串发送给通道
		channel <- fmt.Sprintf("%s: %v", header, rand.Int31()) // 阻塞状态 后边代码不执行
		time.Sleep(time.Second)

	}
}

func Customer(channel <-chan string) {
	for msg := range channel { // channel 关闭时自动退出循环
		fmt.Println(msg)
	}
	fmt.Println("所有数据消费完毕")
}
// --------------------------------------------------------------- */

/*// 例子2 ----------------------------------------------------------
func generateCounter() func() int {
	// 外部函数中定义的变量 count
	count := 0

	// 返回一个闭包函数，该闭包函数可以访问外部函数中的变量 count
	return func() int {
		count++
		return count
	}
}
// --------------------------------------------------------------- */

/*// 例子3 ----------------------------------------------------------
type MySlice[T int | float32] []T

func (s MySlice[T]) sum() T {
	var sum T

	for _, v := range s {
		sum += v
	}

	return sum
}

func printArray[T string | int](strArr []T) {
	for _, i := range strArr {
		fmt.Println(i)
	}
}
// --------------------------------------------------------------- */

/* // 例子4 ----------------------------------------------------------
type Code struct {
	name string
	sex  int
}

// --------------------------------------------------------------- */

func main() {

	// 例子1 ----------------------------------------------------------
	// 创建一个字符串类型的通道
	/*channel := make(chan string)
	// 创建producer()函数的并发goroutine
	go Producer("cat", channel)
	go Producer("dog", channel)

	go func() {
		time.Sleep(10 * time.Second)
		close(channel) // 安全关闭 channel
	}()

	// 数据消费函数
	Customer(channel)*/
	// --------------------------------------------------------------

	// 例子2 ----------------------------------------------------------
	// 外部函数返回一个闭包函数
	/*generator := generateCounter()

	// 使用闭包函数进行计数
	fmt.Println(generator()) // 输出: 1
	fmt.Println(generator()) // 输出: 2
	fmt.Println(generator()) // 输出: 3*/
	// --------------------------------------------------------------

	// 例子3 ----------------------------------------------------------
	/*strArr := []string{"tom", "jeck", "rose", "jerry"}
	printArray(strArr)

	m := MySlice[int]{1, 2, 3}
	fmt.Println(m.sum())*/
	// --------------------------------------------------------------

	// 例子4 ----------------------------------------------------------
	/*start := time.Now() // 开始时间
	codes := make([]*Code, 0, 100000000)

	// 方法1
	//for i := 0; i < 100000000; i++ {
	//	c := new(Code)
	//	c.name = "tom"
	//	c.sex = i
	//	codes = append(codes, c)
	//}

	// 方法2
	var wg sync.WaitGroup
	wg.Add(10)
	slices := make([][]*Code, 10)

	for i := 0; i < 10; i++ {
		go func(i int) {
			defer wg.Done()
			tmp := make([]*Code, 0, 10000000) // 预分配容量
			for i := 0; i < 10000000; i++ {
				c := new(Code)
				c.name = "tom"
				c.sex = i
				tmp = append(tmp, c)
			}
			slices[i] = tmp
		}(i)
	}

	wg.Wait()
	// 合并
	for _, s := range slices {
		codes = append(codes, s...)
	}

	end := time.Now() // 结束时间

	fmt.Printf("length:%d\n", len(codes)) // 长度
	fmt.Println("耗时:", end.Sub(start))    // 耗时*/
	// --------------------------------------------------------------
}
