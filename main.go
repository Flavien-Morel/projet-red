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
	var choice [4]string
	Interfac.ClearConsole()
	fmt.Println("let her and your name:")
	fmt.Print("")
	fmt.Scan(&nickname)
	Interfac.ClearConsole()

	choice = Interfac.InterSpecie()
	Interfac.ClearConsole()

	var player = user.Init(nickname, choice)
	inventory.Addinventory(&player, "Plume")
	Interfac.Interface(player)

}
