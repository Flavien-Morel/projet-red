package Interfac

import (
<<<<<<< HEAD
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
=======
    "fmt"
    "projet_red/item"
)

func Interface() {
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
    Interface()
}

func InterBlackSmith() {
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
    InterBlackSmith()
}

func InterShop() {
    var i int

    fmt.Println("Hello hero welcom to my shop.What do you want ?")

    fmt.Println("1 chain")
    fmt.Println("2 circuit board")
    fmt.Println("3 battery")
    fmt.Println("4 iron ingot")
    fmt.Println("5 gear")
    fmt.Println("6 head gasket")

    fmt.Print("Type a number: ")
    fmt.Scan(&i)

    if i >= 1 && i <= 6 {

        item.ItemShop(i)
        return
    }
    InterShop()
>>>>>>> user
}