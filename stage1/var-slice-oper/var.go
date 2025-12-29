package main

import (
	"fmt"
	"strings"
)

//mais sobre em https://pkg.go.dev/strings

func Varss(){
	fmt.Println("////// strings ///////")
	//string metodos
	var fraseM string = "MACARRÃO A MILANESA"
	frasem := "esta é uma fase minuscula"

	fraseM = transformemMin(fraseM) //vira minuscula
	fmt.Println("1- ",fraseM)

	frasem = transformemMai(frasem)

	fmt.Println("2- ",frasem)

	fmt.Println("3- ",strings.Compare(frasem, fraseM))

	fmt.Println("4- ", strings.Join([]string{"strings"}, "edrio"))

	alterfrase := func (r rune) rune{
		switch{
		case r == 'a' :
			return 'A'
		}
		return r
	}

	fmt.Println("5 - ", strings.Map(alterfrase, "aberto o cachorro"))

}


func transformemMin(s string) string{
	sM := strings.ToLower(s)

	return sM
}

func transformemMai(s string) string{
	sm := strings.ToUpper(s)

	return  sm
}



