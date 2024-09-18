package user

import (
	"fmt"
)

type User struct {
	Nickname          string
	Specie            int
	Life_max          int
	Life              int
	Level             int
	Inventoryuserslot int
	Inventory         [30]string
}

// nickname
func Init(nickname string, Specie int) User {
	var player = User{
		Nickname:          nickname,
		Specie:            Specie,
		Life_max:          200,
		Life:              10,
		Level:             1,
		Inventoryuserslot: 10,
	}
	return player
}

func DisplayInfo(player *User) {
	fmt.Println(" _ _ _ _ _ ", player.Nickname, " _ _ _ _ _ ")
	fmt.Println("Species:", player.Specie)
	fmt.Println("Species:", Life_max.Life_max)
	fmt.Println("Species:", Life.Life)
	fmt.Println("Species:", Level.Level)
	fmt.Println("Species:", Specie.Specie)
}
