package dead

import (
	"fmt"
	"projet_red/user"
)

func Dead(Life *user.User) {
	if Life.Life <= 0 {
		Life.Life = Life.Life_max / 2
		fmt.Println("You're dead")
	}
	return
}
