package main

import "fmt"

// const 来定义枚举类型
const(
	// 可以在const()添加一个关键字 iota，每行的iota都会累加1，第一行的iota的默认值是0
	BEIJIN = 10*iota
	SHANGHAI 
	SHANGZHEN 
)

const (
	a, b = iota + 1, iota + 2
	c,d
	e,f

	g,h = iota *2,iota*3
	i,k
)

func main() {
	// 常量（只读属性）
	const length int = 10

	fmt.Println("length =", length)

	//length = 100 常量是不允许修改的

	fmt.Println("BEIJING = ", BEIJIN)
	fmt.Println("SHANGHAI = ", SHANGHAI)
	fmt.Println("SHENZHENG = ", SHANGZHEN)

	fmt.Println("a=",a,"b=",b)
	fmt.Println("c=",c,"d=",d)
	fmt.Println("e=",e,"f=",f)
	fmt.Println("g=",g,"h=",h)
	fmt.Println("i=",i,"k=",k)
}