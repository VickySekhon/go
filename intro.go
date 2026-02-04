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

	

}