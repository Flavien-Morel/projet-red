package Species

import (
	"fmt"
)

type Speciesstruct struct {
	Name    string
	Pv      int
	Dammage int
	Speed   int
}

func Species(i int) Speciesstruct {

	if i >= 1 && i <= 3 { //verif imput
		fmt.Println(i)
	}

	if i == 1 {
		fmt.Println("Space Marine")
		var caractere = Speciesstruct{
			Name:    "Space Marine", //name
			Pv:      100,            //pv
			Dammage: 50,             //dammage
			Speed:   50,             //speed
		}
		return caractere
	}

	if i == 2 {
		fmt.Println("Orc")
		var caractere = Speciesstruct{
			Name:    "Orc", //name
			Pv:      150,   //pv
			Dammage: 75,    //dammage
			Speed:   25,    //speed
		}
		return caractere
	}

	if i == 3 {
		fmt.Println("Tau")
		var caractere = Speciesstruct{
			Name:    "Tau", //name
			Pv:      80,    //pv
			Dammage: 30,    //dammage
			Speed:   75,    //speed
		}
		return caractere
	}
	var caractere = Speciesstruct{
		Name: "error",
	}
	return caractere
}
