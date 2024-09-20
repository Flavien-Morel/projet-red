package user

// Gives structure for the player variable
type User struct {
	Nickname          string
	Specie            string
	Life_max          string
	Life              int
	Level             int
	Dammage           string
	Speed             string
	Inventoryuserslot int
	Inventory         [30]string
}

// Initializes the player's stats at the very beginning
func Init(nickname string, Specie [4]string) User {
	var player = User{
		Nickname:          nickname,
		Specie:            Specie[0],
		Life_max:          Specie[1],
		Life:              10,
		Level:             1,
		Dammage:           Specie[2],
		Speed:             Specie[3],
		Inventoryuserslot: 10,
	}
	return player
}
