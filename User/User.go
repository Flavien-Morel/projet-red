package user

import "projet_red/Species"

// Gives structure for the player variable
type User struct {
	Nickname          string
	Specie            string
	Life_max          int
	Life              int
	Level             int
	Dammage           int
	Speed             int
	Inventoryuserslot int
	Inventory         [30]string
}

// Initializes the player's stats at the very beginning
func Init(nickname string, Specie Species.Speciesstruct) User {
	var player = User{
		Nickname:          nickname,
		Specie:            Specie.Name,
		Life_max:          Specie.Pv,
		Life:              Specie.Pv / 2,
		Level:             1,
		Dammage:           Specie.Dammage,
		Speed:             Specie.Speed,
		Inventoryuserslot: 10,
	}
	return player
}
