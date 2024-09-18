package user

type User struct {
	Nickname          string
	Specie            int
	Life_max          int
	Life              int
	Inventoryuserslot int
	Inventory         [30]string
}

// nickname
func NewUser(nickname string, Specie int) User {
	var player = User{
		Nickname:          nickname,
		Specie:            Specie,
		Life_max:          200,
		Life:              10,
		Inventoryuserslot: 10,
	}
	return player
}
