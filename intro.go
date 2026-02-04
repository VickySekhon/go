package main
import ("fmt")

func main() {
	fmt.Println("Hello World!")
  	// this is a comment
	/*
		multi-line comment
	*/

	// variables (not allowed unused, and := (declaration + assignment and cannot be used outside of function) vs = (declarable anywhere))
	var student1 string = "John" //type is string
  	var student2 = "Jane" //type is inferred
	t := 5
	t = 2
	fmt.Println(student1)
	fmt.Println(student2)
	fmt.Println(t)

	
	// all types are int 
	var a, b, c int = 5,10,15
	fmt.Println(a,b,c)
	
	// inferred types
	var d, e, f = "vicky", "sekhon", 22
	fmt.Println(d,e,f)

	// block declaration
	var (
		g, h string = "vick", "sekhon"
	)
	fmt.Println(&g, &h)
	fmt.Println(*&g, *&h)
	
	*&g = "something"
	fmt.Println(g)

	// Different types of printing
	const SEKHON string = "sekhon"
	fmt.Printf("My name is %v (%T). Whoops that's my last name!\n", SEKHON, SEKHON)

	
	// Formatting
	var i = 15
	fmt.Printf("%v\n", i)
	fmt.Printf("%#v\n", i) // go syntax
	fmt.Printf("%T\n", i) // Type
	
	fmt.Printf("%b\n", i) // binary

	fmt.Printf("%d\n", i) // decimal 
	fmt.Printf("%+d\n", i) // with sign
	
	fmt.Printf("%o\n", i) // octal
	fmt.Printf("%O\n", i) // explicit
	
	fmt.Printf("%x\n", i) // hex
	fmt.Printf("%#x\n", i) // explicit
	
	fmt.Printf("%5d\n", i) // 5 padding space left
	fmt.Printf("%-5dhi\n", i) // 5 padding space right
	fmt.Printf("%05d\n", i) // zeroes

	// i = "string" // this fails, cannot change value types after assignment in go since they are fixed at compile time
	j := "apple"
	fmt.Printf("%s\n", j)
	fmt.Printf("%07s\n", j)
	fmt.Printf("%q\n", j) // quotes
	fmt.Printf("%x\n", j) // hex dump
	
	fmt.Printf("% x\n", j) // hex dump with spaces
	
	// boolean
	fmt.Printf("%t\n", j==j)

	





	
	

}