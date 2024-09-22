package figth

import (
	"fmt"
	"math/rand"
	dead "projet_red/Dead"
	"projet_red/Species"
	Interfac "projet_red/interface"
	"projet_red/user"
	"time"
)

type Boss struct {
	Specie  string
	Pv      int
	Dammage int
	Speed   int
}

// To do the round by turn
func Figth_Turn_by_turn(player *user.User) {
	var Bosscaractere = Bossinit()
	for {
		fmt.Println("")
		figthUser(player, Bosscaractere)
		dead.Dead(player)
		figthBoss(player, Bosscaractere)
		if Bosscaractere.Pv <= 0 {
			fmt.Println("Your are win")
			return
		}
		Interfac.ClearConsole()
	}
}

// initializes the Boss
func Bossinit() Boss {
	var choiceboss = rand.Intn(3) + 1 // Génère un entier aléatoire entre 0 et 9
	fmt.Println(choiceboss)
	if choiceboss <= 0 {
		Bossinit()
	}
	var Speciecaractere = Species.Species(choiceboss)
	var Bosscaractere = Boss{
		Specie:  Speciecaractere.Name,
		Pv:      Speciecaractere.Pv,
		Dammage: Speciecaractere.Dammage,
		Speed:   Speciecaractere.Speed,
	}
	return Bosscaractere
}

// Player Action Interface
func figthUser(player *user.User, Bosscaractere Boss) {
	var choice int
	fmt.Println(player.Nickname, ": ", player.Life)
	fmt.Println(Bosscaractere.Specie, ": ", Bosscaractere.Pv)
	for {
		fmt.Println("1-Attack")
		fmt.Println("2-Skip your turn")

		fmt.Println("")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			Bosscaractere.Pv = Bosscaractere.Pv - player.Dammage
			fmt.Println("Your Attack")
			break
		case 2:
			fmt.Println("Your Skip your turn")
			break
		default:

		}
	}
	time.Sleep(3 * time.Second)
}

// Boss Action Interface
func figthBoss(player *user.User, Bosscaractere Boss) {
	time.Sleep(time.Duration(rand.Intn(300)+1) * time.Millisecond)

	var choice = rand.Intn(2) + 1

	switch choice {
	case 1:
		player.Life = player.Life - Bosscaractere.Dammage
		fmt.Println("Bos Attack")
		break
	case 2:
		fmt.Println("Your Skip your turn")
		break
	default:

	}
	time.Sleep(3 * time.Second)
}
