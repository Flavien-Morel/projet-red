package main

import (
	"fmt"
	Interfac "projet_red/interface"
	"projet_red/inventory"
	"projet_red/user"
)

//func main() {
//	colored := fmt.Sprintf("\x1b[%dm%s\x1b[0m", 34, "Hello")
//	fmt.Println(colored)
//}

func main() {
	var nickname string
	var choice int
	fmt.Println("let her and your name:")
	fmt.Print("")
	fmt.Scan(&nickname)
	for {
		fmt.Println("what kind of species do you want to:")
		fmt.Print("")
		fmt.Scan(&choice)

		if choice >= 1 && choice <= 3 {
			break
		}
	}
	var player = user.Init(nickname, choice)

	inventory.Addinventory(&player, "chain")
	inventory.Addinventory(&player, "gear")
	inventory.Addinventory(&player, "iron ingot")
	fmt.Println(player)
	fmt.Println(inventory.Checkinventory(&player, "Plume"))
	inventory.Removeinventory(&player, "Plume")
	fmt.Println(player)
	inventory.Addinventory(&player, "joie1")
	fmt.Println(player)
	//user.DisplayInfo(&player)
	Interfac.Interface(player)
}
