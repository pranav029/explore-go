package main

import (
	"fmt"
	"os"
	"sync"
	"time"
)

func main() {
	// exploreArgs()
	// exploreClosure()
	// explorePointer()
	// exploreStruct()
	// exploreInterfaces()
	// exploreEnums()
	// exploreGenerics()
	// exploreGoroutines()
	exploreWaitGroup()
}

/*
Argsuments Exploration
*/
func exploreArgs() {
	args := os.Args[1:]
	printName("Avishek")
	printArgs(func() []string {
		return args
	})
}

func printName(name string) {
	fmt.Println("Name:", name)
}

func printArgs(getArgs func() []string) {
	args := getArgs()
	argLen := len(args)
	fmt.Println(argLen)
	for i, arg := range args {
		fmt.Printf("Arg %d: %s\n", i+1, arg)
	}
	fmt.Println("Arguments:", args)
}

/*
	Closure Exploration
*/

func exploreClosure() {
	increment := getCounter()
	fmt.Println(increment())
	fmt.Println(increment())
}

func getCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

/*
Pointer Exploration
*/
func explorePointer() {
	num := 10
	pointer(&num)
	fmt.Println("Value in main after function call: ", num)
}

func pointer(num *int) {
	var reference *int = num
	fmt.Println(reference)
	*num++
	fmt.Println("After incrementing inside function: ", *num)
}

/*
Struct Exploration
*/
type Address struct {
	city      string
	state     string
	createdAt time.Time
}

type Student struct {
	name    string
	age     int
	address Address
}

func newStudent(name string, age int, address Address) *Student {
	return &Student{
		name:    name,
		age:     age,
		address: address,
	}
}

func (s Student) getInfo() string {
	fmt.Println(s.address)
	return fmt.Sprintf("Name: %s, Age: %d", s.name, s.age)
}

func (s *Student) setAge(age int) {
	s.age = age
}

func exploreStruct() {
	address := Address{
		city:      "New York",
		state:     "NY",
		createdAt: time.Now(),
	}
	student := newStudent("John Doe", 25, address)
	fmt.Printf("Student Info: %s\n", student.getInfo())
	student.setAge(26)
	fmt.Printf("After setAge call, Student Info: %s\n", student.getInfo())
}

/*
Interface Exploration
*/

type Gateway interface {
	pay(amount float32)
}

type Razorpay struct {
	print func(format string, a ...any) (n int, err error)
}

func (r Razorpay) pay(amount float32) {
	r.print("Paid %.2f using Razorpay\n", amount)
}

type Paypal struct {
	print func(format string, a ...any) (n int, err error)
}

func (p Paypal) pay(amount float32) {
	p.print("Paid %.2f using Paypal\n", amount)
}

type Payment struct {
	gateway Gateway
}

func exploreInterfaces() {
	razorpay := Razorpay{
		fmt.Printf,
	}
	paypal := Paypal{
		fmt.Printf,
	}

	payment1 := Payment{gateway: razorpay}
	payment2 := Payment{gateway: paypal}

	payment1.gateway.pay(100.0)
	payment2.gateway.pay(200.0)
}

/*
Enum Exploration
*/

type Status int
type Role string

const (
	Active Status = iota
	Deactive
)

const (
	Admin Role = "ADMIN"
	User  Role = "USER"
)

func printEnum(status Status, role Role) {
	fmt.Printf("Status: %d, Role: %s\n", status, role)
}

func exploreEnums() {
	printEnum(Active, Admin)
	printEnum(Deactive, User)
}

/*
Generics Exploration
*/

func exploreGenerics() {
	printSlice([]int{1, 2, 3, 4, 5})
	printSlice([]string{"Go", "Generics", "Are", "Powerful"})
	printSlice2([]int32{10, 20, 30})
}

func printSlice[T any](s []T) {
	for i, v := range s {
		fmt.Printf("Index %d: %v\n", i, v)
	}
}

func printSlice2[T int32 | string](items []T) {
	for i, v := range items {
		fmt.Printf("Index %d: %v\n", i, v)
	}
}

/*
Goroutines Exploration
*/
func exploreGoroutines() {
	for i := range 5 {
		go task(i)
		go func() {
			fmt.Printf("Anonymous Task without %d is starting\n", i)
		}()
		go func(id int) {
			fmt.Printf("Anonymous Task %d is starting\n", id)
		}(i)
	}

	time.Sleep(2 * time.Second)
}

func task(id int) {
	fmt.Printf("Task %d is starting\n", id)
}

/*
WaitGroup Exploration
*/

func exploreWaitGroup() {
	wg := sync.WaitGroup{}

	for i := range 5 {
		wg.Add(1)
		go taskWait(i, &wg)
	}

	wg.Wait()
}

func taskWait(id int, wg *sync.WaitGroup) {
	defer func() {
		fmt.Printf("Task %d is done\n", id)
	}()
	defer wg.Done() // defer always runs at the end of the function
	fmt.Printf("Task %d is starting\n", id)
}
