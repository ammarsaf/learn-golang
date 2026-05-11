package main

import (
	"fmt"
	"strconv"
	"time"
)

// receiver struct
type Vertex struct {
	X, Y float64
}

func double(x *int) { // pointer as argument
	*x = *x * 2 // derefrence the address as value and process
}

func double_v2(x int) int {
	return x * 2
}

// method with receiver v
func (v Vertex) Scale(f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

// interface
type Speaker interface {
	Speak() string
}

// struct
type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return d.Name + "says woof!"
}

func do(i interface{}) {
	switch s := i.(type) {
	case int:
		fmt.Printf("This %d is int\n", s)
	case string:
		fmt.Printf("This %s is string\n", s)
	default:
		fmt.Println("Not sure")
	}
}

func testGoroutine() {
	fmt.Println("This is Goroutine")
}

func main() {

	// pointer
	i := 32
	p := &i

	fmt.Println(*p)
	*p = 111

	v := Vertex{1, 2}
	fmt.Println(v.X)

	// struct literals?

	// arrays
	var a [2]string // size of array
	a[0] = "hey"
	a[1] = "llo"
	fmt.Println((a))

	var b []string
	b = append(b, "yooo")
	fmt.Println((b))

	var some_nil *int
	some_nil = nil
	if some_nil == nil {
		fmt.Println("is aa nill")
	}

	//maps
	var m map[string]Vertex
	m = make(map[string]Vertex)
	m["test"] = Vertex{123, 213}
	fmt.Println(m)

	elem := m["test"]
	fmt.Println((elem))

	x := 300
	fmt.Println(x)
	fmt.Println(&x) // return memory address

	mypointer := &x // get the address of variable
	fmt.Println(mypointer)
	fmt.Println(*mypointer) // get value of the address

	double(&x) // passing address
	fmt.Println(x)

	test_x := 20
	cop_x := double_v2(test_x)
	fmt.Println(cop_x)

	var s Speaker = Dog{Name: "jack"}
	//j := s.(Dog)     // basic assertion
	d, ok := s.(Dog) // safe assertion, like if isinstance(object, class)
	fmt.Println(d.Name)
	fmt.Println(ok)

	do("Hello")
	do(123)

	i, err := strconv.Atoi("42")
	if err != nil {
		fmt.Printf("could not convert number")
		return
	}

	go testGoroutine()
	fmt.Println("test go")
	time.Sleep(time.Second)

}
