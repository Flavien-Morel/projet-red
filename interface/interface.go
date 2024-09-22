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

		fmt.Println("")
		fmt.Print("To exit type 1: ")
		fmt.Scan(&i)

		if i == 1 {
			ClearConsole()
			return
		}
		ClearConsole()
	}
}

func AccessInventory(player *user.User) {
	var i int
	for {
		fmt.Print("| ")
		for i < len(player.Inventory) {
			if player.Inventory[i] != "" {
				fmt.Print(player.Inventory[i], " | ")
			}
			i++
		}

		fmt.Println("")
		fmt.Println("")
		fmt.Print("To exit type 1: ")
		fmt.Scan(&i)

		if i == 1 {
			ClearConsole()
			return
		}
	}
}

func Interface(player user.User) {
	var i int

	fmt.Println("1-Player Info")
	fmt.Println("2-inventory")
	fmt.Println("3-fight")
	fmt.Println("4-shop")
	fmt.Println("5-blakcsmith")
	fmt.Println("6-Leave")

	fmt.Print("Type a number: ")
	fmt.Scan(&i)

	switch i {
	case 1:
		ClearConsole()
		DisplayInfo(&player)
	case 2:
		ClearConsole()
		AccessInventory(&player)
	case 3:
		ClearConsole()
		fmt.Println("Its not well to be nasty")
		for {
			fmt.Println("")
			fmt.Print("To exit type 1: ")
			fmt.Scan(&i)

			if i == 1 {
				break
			}
		}
	case 4:
		ClearConsole()
		InterShop()
		Interface(player)
	case 5:
		ClearConsole()
		//InterBlackSmith()
		fmt.Println("Watch patiently will forge it and in RTT")
		for {
			fmt.Println("")
			fmt.Print("To exit type 1: ")
			fmt.Scan(&i)

			if i == 1 {
				break
			}
		}
	case 6:
		ClearConsole()
		fmt.Println("Press ALT+F4")
		return
	default:
		ClearConsole()
		fmt.Println("Give a number")
		fmt.Println(" ")
		Interface(player)
	}

	ClearConsole()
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
	ClearConsole()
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

	fmt.Println("")
	fmt.Print("Type a number: ")
	fmt.Scan(&i)

	if i >= 1 && i <= 6 {

		item.ItemShop(i)
		fmt.Println("")
		return
	}

	if i == 7 {
		ClearConsole()
		return
	}
	ClearConsole()
	InterShop()
}

func InterSpecie() Species.Speciesstruct {

	var i int

	fmt.Println("Welcome,choose your species")

	fmt.Println("1 space marine:the Space Marines, also known as the Adeptus Astartes, are superhuman warriors who fight for the Imperium of Man. They wear mechanised suits of armour and have modified genomes that grant them superhuman strength and endurance.")
	fmt.Println("2 Orc:the orc is a big green creature ,not very smart but really strong")
	fmt.Println("3 Tau:The tau is a humanoide alien ,is really smart but not really strong ")

	fmt.Print("what kind of species do you want to:")
	fmt.Scan(&i)

	if i >= 1 && i <= 3 {

		var caracter = Species.Species(i)
		if caracter.Name != "error" {
			return caracter
		}

	}
	ClearConsole()
	return InterSpecie()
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
