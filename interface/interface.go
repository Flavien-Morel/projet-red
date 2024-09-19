package Interfac

import (
	"fmt"
	"projet_red/item"
	"projet_red/user"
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
		if i == 4 {
			InterBlackSmith()
		}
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
}

// Displays character information
func DisplayInfo(player *user.User) {
	var i int

	for {

		fmt.Println(" _ _ _ _ _ ", player.Nickname, " _ _ _ _ _ ")
		fmt.Println("Species:", player.Specie)
		fmt.Println("Life_max:", player.Life_max)
		fmt.Println("Life:", player.Life)
		fmt.Println("Level:", player.Level)
		fmt.Println("Inventoryuserslot:", player.Inventoryuserslot)

		fmt.Print("To exit type 1: ")
		fmt.Scan(&i)

		if i == 1 {
			return
		}
	}
}

func AccessInventory(player *user.User) {
	var i int

	fmt.Print("| ")
	for i < len(player.Inventory) {
		if player.Inventory[i] != "" {
			fmt.Print(player.Inventory[i], " | ")
		}
		i++
	}
}
