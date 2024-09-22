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
	Interfac.ClearConsole()
	fmt.Println("let her and your name:")
	fmt.Print("")
	fmt.Scan(&nickname)
	Interfac.ClearConsole()

	var choice = Interfac.InterSpecie()
	Interfac.ClearConsole()

	var player = user.Init(nickname, choice)
	inventory.Addinventory(&player, "Plume")
	Interfac.Interface(player)
	//for {
	//	fmt.Println(player.Life)
	//	dead.Dead(&player)
	//	player.Life = player.Life - 1
	//}
	inventory.Addinventory(&player, "joie")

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
