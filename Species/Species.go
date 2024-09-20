package Species

import (
	"fmt"
)

func Species(i int) [4]string {

	var caractere [4]string

	if i >= 1 && i <= 3 { //verif imput
		fmt.Println(i)
	}

	if i == 1 {
		fmt.Println("Space Marine")
		caractere[0] = "Space Marine" //name
		caractere[1] = "100"          //pv
		caractere[2] = "50"           //dammage
		caractere[3] = "50"           //speed
	}

	if i == 2 {
		fmt.Println("Orc")
		caractere[0] = "Orc" //name
		caractere[1] = "150" //pv
		caractere[2] = "75"  //dammage
		caractere[3] = "25"  //speed
	}

	if i == 3 {
		fmt.Println("Tau")
		caractere[0] = "Tau" //name
		caractere[1] = "80"  //pv
		caractere[2] = "30"  //dammage
		caractere[3] = "75"  //speed
	}
	return caractere
}
