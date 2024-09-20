package item

import (
	"fmt"
)

func ItemShop(i int) {

	if i == 1 {
		fmt.Println("Give chain")
	}
	if i == 2 {
		fmt.Println("Give circuit board")
	}
	if i == 3 {
		fmt.Println("Give battery")
	}
	if i == 4 {
		fmt.Println("Give iron ingot")
	}
	if i == 5 {
		fmt.Println("Give gear")
	}
	if i == 6 {
		fmt.Println("Give head gasket")
	}

}

func Itemsmith(i int) {

	var dps int

	if i >= 1 && i <= 3 {
		fmt.Println(i)
	}

	if i == 1 {
		fmt.Println("chainsword")
		dps = 50 //dammege
	}
	if i == 2 {
		fmt.Println("energy sword")
		dps = 100
	}
	if i == 3 {
		fmt.Println("whip")
		dps = 25
	}
	fmt.Println("DPS:", dps)
}
