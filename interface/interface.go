package interface

import (
	"fmt"
)

func interface() {
	var i int

	fmt.Println("1-fight")
	fmt.Println("2-iventory")
	fmt.Println("3-shop")
	fmt.Println("4-blakcsmith")
	fmt.Println("5-Leave")

	fmt.Print("Type a number: ")
	fmt.Scan(&i)

	if i >= 1 && i <= 5 {
		fmt.Println(i)
	}
	interface()
}

func InterBlackSmith(){
	var i int

	fmt.Println("1-fight")
	fmt.Println("2-iventory")
	fmt.Println("3-shop")
	fmt.Println("4-blakcsmith")
	fmt.Println("5-Leave")

	fmt.Print("Type a number: ")
	fmt.Scan(&i)

	if i >= 1 && i <= 5 {
		fmt.Println(i)
	}
	interface()
}

func InterShop(){
	var i int

	fmt.Println("1-fight")
	fmt.Println("2-iventory")
	fmt.Println("3-shop")
	fmt.Println("4-blakcsmith")
	fmt.Println("5-Leave")

	fmt.Print("Type a number: ")
	fmt.Scan(&i)

	if i >= 1 && i <= 5 {
		fmt.Println(i)
	}
	interface()
}