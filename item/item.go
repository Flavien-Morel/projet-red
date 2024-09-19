package item

import (
	"fmt"
	"projet_red/inventory"
	"projet_red/user"
)

func ItemShop(i int) {

	if i >= 1 && i <= 8 {
		fmt.Println(i)
	}

	if i == 1 {
		fmt.Println("chain")
	}
	if i == 2 {
		fmt.Println("circuit board")
	}
	if i == 3 {
		fmt.Println("battery")
	}
	if i == 4 {
		fmt.Println("iron ingot")
	}
	if i == 5 {
		fmt.Println("gear")
	}
	if i == 6 {
		fmt.Println("head gasket")
	}
	if i == 7 {
		fmt.Println("feather")
	}
	if i == 8 {
		fmt.Println("back")
	}

}

func Itemsmith(player user.User, i int) {

	var dps int

	if i >= 1 && i <= 3 {
		fmt.Println(i)
	}

	if i == 1 {
		fmt.Println("chainsword")
		dps = 50 //damage
		inventory.Checkremoveinventory(&player, "chain")
		inventory.Checkremoveinventory(&player, "iron ingot")
		inventory.Checkremoveinventory(&player, "gear")
		inventory.Addinventory(&player, "Plume")
	}
	if i == 2 {
		fmt.Println("energy sword")
		dps = 100
		inventory.Checkremoveinventory(&player, "battery")
		inventory.Checkremoveinventory(&player, "iron ingot")
		inventory.Checkremoveinventory(&player, "circuit board")
	}
	if i == 3 {
		fmt.Println("whip")
		dps = 25
		inventory.Checkremoveinventory(&player, "feather")
		inventory.Checkremoveinventory(&player, "head gasket")
	}
	fmt.Println("DPS:", dps)
}
