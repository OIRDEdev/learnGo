package main

import "fmt"

func SlicessCriar(){
	//crinado slice em Go por inferencia e por var
	slicevainferecia := []int{1,2,5,6}
	ApeendinslicesDireto(&slicevainferecia) //passando o endereço pra outra função modificar
	fmt.Println("1- ", slicevainferecia)
	//crindo slice sem ser por inferencia
	var sliceporvar []int = []int{5,6,8,9}
	fmt.Println("2- ", sliceporvar)

	//criando slice com strutcs
	numplusboolslice := []struct{
		i int
		tipo bool 
	}{
		{5, true},
		{6, false},
		{9, true},
	}
	fmt.Println("3- ", numplusboolslice)

	//slice dentro de slices
	slices_dentro_de_slcies := [][]int{{1,2,6}, {789,779}, {10}}
	fmt.Println("4- ",slices_dentro_de_slcies)

	//crinda slices com make com valores zerados
	makesslice := make([]int, 6)
	fmt.Println("5- ", makesslice)


	//cirando slice sem valores
 	makesslice2 := make([][]int, 6)
	fmt.Println("6- ", 	makesslice2)
	//makesslice2[0] = append(makesslice2[0], 5) // colocando o valor direto
	//fmt.Println(makesslice2[0][0])
	num := Pic(5, 6)
	fmt.Println("7- ",num)

	//criando um slice pra modificações aqui
	testeslice := make([][]int, 3)
	appendportipo(&testeslice)
	fmt.Println("8- ", testeslice)

	fmt.Println(bynarysearch(&[]int{1,2,3,4,5,6,7,8,9,10}, 9)) // retorn index
	fmt.Println(wordfilterconuter(&[]string{"edrio", "kevin", "marcela", "marcos", "seilá"}, "kevin")) //retorn index
}

func Pic(dx, dy int) [][]uint8 {
	pics := make([][]uint8, dy)
	for i := range pics{
		tempslice := make([]uint8, 0, dx)
		for j := range dx{	//for j := 0 ; j < dx ; j++
			tempslice = append(tempslice, uint8( i + j))
		}
		pics[i] = tempslice
	}
	
	return pics
	
}

func ApeendinslicesDireto(s *[]int){
	*s = append(*s, 5) //colocando o valor direto
	fmt.Println(*s)
}

func appendportipo(s *[][]int) {
	(*s)[0] =  []int{6, 5, 6} //desreferenciado o s e aplicando a nova slice
	(*s)[1] =  []int{8,6,3,6}

}


func bynarysearch(s *[]int, target int) int{
	var low int
	var high int = len(*s) - 1

	for low <= high{
		meio := (low + high) / 2
		chute := (*s)[meio]
		if chute == target{
			return meio
		}	
		if chute > target{
			high = meio - 1 
		}else {
			low = meio + 1 
		}
				
	}
	return -1
}

func wordfilterconuter(s *[]string,list string)  int{
	for i := 0; i < len(*s); i++{
		if((*s)[i] == list){
			return i
		}
	}

	return 0
}
