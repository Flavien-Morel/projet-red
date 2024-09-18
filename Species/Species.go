package Species

import (
	"fmt"
)

func Species(i int) {

	var caractere [3]string

	if i >= 1 && i <= 3 {
		fmt.Println(i)
	}

	if i == 1 {
		fmt.Println("Space Marine")
		caractere[0] = "100"
		caractere[1] = "50"
		caractere[2] = "50"
	}

	if i == 2 {
		fmt.Println("Orc")
		caractere[0] = "150"
		caractere[1] = "75"
		caractere[2] = "25"
	}

	if i == 3 {
		fmt.Println("Tau")
		caractere[0] = "80"
		caractere[0] = "30"
		caractere[0] = "75"
	}
}
