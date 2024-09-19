package user

// Gives structure for the player variable
type User struct {
	Nickname          string
	Specie            int
	Life_max          int
	Life              int
	Level             int
	Inventoryuserslot int
	Inventory         [30]string
}

// Initializes the player's stats at the very beginning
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
