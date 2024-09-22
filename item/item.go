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
	var item1 int
	var item2 int
	var item3 int

	if i >= 1 && i <= 3 {
		fmt.Println(i)
	}

	if i == 1 {
		fmt.Println("chainsword")                          // nom item
		dps = 50                                           //damage
		item1 = inventory.Checkinventory(&player, "chain") //chekf ih then have this item
		item2 = inventory.Checkinventory(&player, "iron ingot")
		item3 = inventory.Checkinventory(&player, "gear")
		if item1 == 1 && item2 == 1 && item3 == 1 { //verification sythem
			inventory.Removeinventory(&player, "chain") //remove this item
			inventory.Removeinventory(&player, "iron ingot")
			inventory.Removeinventory(&player, "gear")
			inventory.Addinventory(&player, "chainsword") //add the imte into player
		}
	}
	if i == 2 {
		fmt.Println("energy sword")
		dps = 100
		item1 = inventory.Checkinventory(&player, "battery")
		item2 = inventory.Checkinventory(&player, "iron ingot")
		item3 = inventory.Checkinventory(&player, "circuit board")
		if item1 == 1 && item2 == 1 && item3 == 1 {
			inventory.Removeinventory(&player, "battery")
			inventory.Removeinventory(&player, "iron ingot")
			inventory.Removeinventory(&player, "circuit board")
			inventory.Addinventory(&player, "energy sword")
		}
	}
	if i == 3 {
		fmt.Println("whip")
		dps = 25
		item1 = inventory.Checkinventory(&player, "feather")
		item2 = inventory.Checkinventory(&player, "head gasket")
		if item1 == 1 && item2 == 1 {
			inventory.Removeinventory(&player, "feather")
			inventory.Removeinventory(&player, "head gasket")
			inventory.Addinventory(&player, "whip")

		}
	}
	fmt.Println("DPS:", dps)
	if item1 == 0 || item2 == 0 || item3 == 0 {
		fmt.Println("You dont have all of the item for this craft")
	}

}
