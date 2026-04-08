package main

import "fmt"

func main() {
	// 1. 声明并初始化不同类型的变量
	var age int = 25
	var height float64 = 1.75
	var name string = "Bob"
	var isStudent bool = false

	// 2. 使用短变量声明语法
	score := 95.5
	city := "Beijing"

	// 3. 尝试声明未使用的变量（会触发编译器警告）
	// var unusedVar string = "This variable is not used"

	// 打印所有变量
	fmt.Println("age:", age)
	fmt.Println("height:", height)
	fmt.Println("name:", name)
	fmt.Println("isStudent:", isStudent)
	fmt.Println("score:", score)
	fmt.Println("city:", city)
}
