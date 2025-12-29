package main

import (
	"fmt"
	"math"
)

func Oper(){
	soma := 2 + 2
	division := 10 / 5
	resto := 10 % 3
	mult := 10 * 5
	sub := 10 - 15
	pot := 10^2 
	pows := math.Floor(math.Exp(6))
	
	conversao(int(pows))
	media, lista := mediaVal(&[]int{5,6,9,10,5,4})
	list := listsemvalorespar(&[]int{1,3,5,9,7,8})
	list2 := removeitemsfromslice(&[]int{1,6,7,8,6}, 2)
	fmt.Println(soma, division, resto, mult, sub, pot, pows, media, lista, *list, *list2)
}

func conversao(i int) float64{
	var f float64 = float64(i)

	return f
}


func mediaVal(list *[]int) (int, []int){
	soma:= 0
	var listi []int
	for i := 0; i < len(*list) ; i++{
		soma = soma + (*list)[i]
		if((*list)[i] % 2 == 0 ){
			listi = append(listi, (*list)[i]) 
		}
	}

	return	soma / len(*list), listi
}

func listsemvalorespar(list *[]int) *[]int{
	var templ []int
	for i := 0; i < len(*list); i++{
		if((*list)[i] % 2 == 1){
			templ = append(templ, (*list)[i])
		}
	}

	return  &templ
}

func removeitemsfromslice(list *[]int, target int) *[]int{
	*list = append((*list)[:target], (*list)[target+1:]...)
	return list
}