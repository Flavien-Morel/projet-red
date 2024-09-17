package inventory

import (
	"fmt"
	"projet_red/user"
)

func Addinventory(slot *user.User, item string) {
	var i = 0
	//#will have to put the inventory variable when it is done
	//var inventoryUserSlot = user.User

	//for i < inventoryUserSlot.Inventory {
	//	if slot[i]! == "" {
	//		slot[i] = item
	//		fmt.Printf(item)
	//	}
	//}
	for i <= 10 {
		i++
		if slot.Inventory[i] == "" {
			slot.Inventory[i] = item
			break
		}
	}
	fmt.Printf("%v", slot.Inventory)
	fmt.Printf("inventaire plein")
}
