package inventory

import (
	"fmt"
	"projet_red/user"
)

func Addinventory(slot *user.User, item string) {
	var i = 0
	var z = 0
	//#will have to put the inventory variable when it is done
	//var inventoryUserSlot = user.User

	//for i < inventoryUserSlot.Inventory {
	//	if slot[i]! == "" {
	//		slot[i] = item
	//		fmt.Printf(item)
	//	}
	//}
	for z <= 10 {
		z++
		if slot.Inventory[z] == item {
			fmt.Printf("You already had the item/n")
			return
		}
	}
	for i <= 10 {
		i++
		if slot.Inventory[i] == "" {
			slot.Inventory[i] = item
			//fmt.Printf(slot.Inventory[i])
			//fmt.Printf("\n")
			return
		}
	}
	fmt.Printf("Full Inventory/n")
}

func Checkinventory(slot *user.User, item string) int {
	var i = 0
	for i <= 10 {
		i++
		if slot.Inventory[i] == item {
			slot.Inventory[i] = ""
			return 1
		}
	}
	return 0
}

func Removeinventory(slot *user.User, item string) {
	var i = 0
	for i <= 10 {
		i++
		if slot.Inventory[i] == item {
			slot.Inventory[i] = ""
			return
		}
	}
	return
}
