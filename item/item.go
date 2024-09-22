package item

import (
	"fmt"
	"projet_red/inventory"
	"projet_red/user"
)

func ItemShop(player *user.User, i int) {

	if i >= 1 && i <= 6 {
		fmt.Println(i)
	}

	if i == 1 {
		inventory.Addinventory(player, "Give chain")
	}
	if i == 2 {
		inventory.Addinventory(player, "Give circuit board")
	}
	if i == 3 {
		fmt.Println("Give battery")
		inventory.Addinventory(player, "Give battery")
	}
	if i == 4 {
		inventory.Addinventory(player, "Give iron ingot")
	}
	if i == 5 {
		inventory.Addinventory(player, "Give gear")
	}
	if i == 6 {
		inventory.Addinventory(player, "Give head gasket")
		if i == 7 {
			inventory.Addinventory(player, "feather")
		}
	}

	//func Itemsmith(player *user.User, i int) {
	//
	//	var dps int
	//	var item1 int
	//	var item2 int
	//	var item3 int
	//
	//	if i == 1 {
	//		fmt.Println("chainsword")
	//		dps = 50 //damage
	//		item1 = inventory.Checkinventory(&player, "chain")
	//		item2 = inventory.Checkinventory(&player, "iron ingot")
	//		item3 = inventory.Checkinventory(&player, "gear")
	//		if item1 == 1 && item2 == 1 && item3 == 1 {
	//			inventory.Removeinventory(&player, "chain")
	//			inventory.Removeinventory(&player, "iron ingot")
	//			inventory.Removeinventory(&player, "gear")
	//			inventory.Addinventory(&player, "chainsword")
	//		}
	//	}
	//	if i == 2 {
	//		fmt.Println("energy sword")
	//		dps = 100
	//		item1 = inventory.Checkinventory(&player, "battery")
	//		item2 = inventory.Checkinventory(&player, "iron ingot")
	//		item3 = inventory.Checkinventory(&player, "circuit board")
	//		if item1 == 1 && item2 == 1 && item3 == 1 {
	//			inventory.Removeinventory(&player, "battery")
	//			inventory.Removeinventory(&player, "iron ingot")
	//			inventory.Removeinventory(&player, "circuit board")
	//			inventory.Addinventory(&player, "energy sword")
	//		}
	//	}
	//	if i == 3 {
	//		fmt.Println("whip")
	//		dps = 25
	//		item1 = inventory.Checkinventory(&player, "feather")
	//		item2 = inventory.Checkinventory(&player, "head gasket")
	//		if item1 == 1 && item2 == 1 {
	//			inventory.Removeinventory(&player, "feather")
	//			inventory.Removeinventory(&player, "head gasket")
	//			inventory.Addinventory(&player, "whip")
	//
	//		}
	//	}
	//	fmt.Println("DPS:", dps)
	//	if item1 == 0 || item2 == 0 || item3 == 0 {
	//		fmt.Println("You dont have all of the item for this craft")
	//	}
	//	return
}
