package Interfac

import (
	"fmt"
	"os"
	"os/exec"
	"projet_red/Species"
	"projet_red/item"
	"projet_red/user"
	"runtime"
)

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

func ClearConsole() {
	switch runtime.GOOS {
	case "windows":
		cmd := exec.Command("cmd", "/c", "cls")
		cmd.Stdout = os.Stdout
		cmd.Run()
	case "darwin", "linux":
		cmd := exec.Command("clear")
		cmd.Stdout = os.Stdout
		cmd.Run()
	default:
		fmt.Println("\n")
	}
}
