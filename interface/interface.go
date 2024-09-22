package Interfac

import (
	"fmt"
	"projet_red/Species"
	"projet_red/item"
	"projet_red/user"
)

func Interface(player user.User) {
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
		if i == 4 {
			InterBlackSmith(player)
		}
	}
	Interface(player)
}

func InterBlackSmith(player user.User) {
	var i int

	fmt.Println("Welcome,what do you want ?")

	fmt.Println("1 chainsword")
	fmt.Println("2 energy sword")
	fmt.Println("3 whip")
	fmt.Println("4 Leave")

	fmt.Print("Type a number: ")
	fmt.Scan(&i)

	if i >= 1 && i <= 4 {

		item.Itemsmith(player, i)
		return
	}
	InterBlackSmith(player)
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
	fmt.Println("7 feather")
	fmt.Println("8 leave")

	fmt.Print("Type a number: ")
	fmt.Scan(&i)

	if i >= 1 && i <= 8 {

		item.ItemShop(i)
		return
	}
	InterShop()
}
func InterSpecie() {

	var i int

	fmt.Println("Welcome,choose your species")

	fmt.Println("1 space marine:the Space Marines, also known as the Adeptus Astartes, are superhuman warriors who fight for the Imperium of Man. They wear mechanised suits of armour and have modified genomes that grant them superhuman strength and endurance.")
	fmt.Println("2 Orc:the orc is a big green creature ,not very smart but really strong")
	fmt.Println("3 Tau:The tau is a humanoide alien ,is really smart but not really strong ")

	fmt.Print("Type a number: ")
	fmt.Scan(&i)

	if i >= 1 && i <= 3 {

		Species.Species(i)
		return
	}
	InterSpecie()
}
