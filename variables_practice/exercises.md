# Go 变量练习习题

## 基础练习

### 1. 变量声明与初始化
- 声明并初始化不同类型的变量（int, float, string, bool）
- 使用短变量声明语法 `:=` 创建变量
- 尝试声明未使用的变量，观察编译器报错

### 2. 变量类型转换
- 将整数转换为浮点数
- 将浮点数转换为整数（注意精度丢失）
- 将整数转换为字符串
- 将字符串转换为整数

### 3. 常量
- 声明不同类型的常量
- 使用 `const` 块声明多个常量
- 尝试修改常量的值，观察编译器报错

### 4. 基本数据类型
- 练习使用 int, float32, float64, string, bool 类型
- 了解 Go 的类型系统，尝试混合类型运算

## 进阶练习

### 5. 零值
- 声明未初始化的变量，观察其零值
- 了解不同类型的零值（0, 0.0, "", false, nil）

### 6. 变量作用域
- 在函数内声明局部变量
- 尝试在函数外访问局部变量，观察编译器报错
- 了解包级变量的作用域

### 7. 类型推断
- 使用 `:=` 让 Go 自动推断变量类型
- 打印变量的类型信息

### 8. 多变量声明
- 使用 `var` 同时声明多个变量
- 使用 `:=` 同时声明多个变量
- 交换两个变量的值（不使用临时变量）

## 挑战练习

### 9. 类型别名
- 创建自定义类型别名
- 了解类型别名与原类型的关系

### 10. 变量命名
- 练习使用 Go 的命名规范（驼峰命名法）
- 尝试使用保留关键字作为变量名，观察编译器报错

## 示例代码

```go
package main

import "fmt"

func main() {
    // 练习 1: 变量声明与初始化
    var age int = 25
    var height float64 = 1.75
    var name string = "Alice"
    var isStudent bool = true
    
    // 短变量声明
    score := 95.5
    
    fmt.Println(age, height, name, isStudent, score)
    
    // 练习 2: 类型转换
    intScore := int(score) // 注意精度丢失
    fmt.Println("Integer score:", intScore)
    
    // 练习 3: 常量
    const Pi = 3.14159
    const Greeting = "Hello"
    
    // 练习 4: 基本数据类型
    var count int = 100
    var price float32 = 9.99
    var message string = "Go is awesome!"
    var isValid bool = true
    
    fmt.Println(count, price, message, isValid)
    
    // 练习 8: 多变量声明
    a, b := 10, 20
    fmt.Println("Before swap:", a, b)
    a, b = b, a
    fmt.Println("After swap:", a, b)
}
```