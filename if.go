package main

import "fmt"

// func main() {
// 	age := 20
// 	if age < 18 {
// 		fmt.Println("Ты ученик")
// 	} else if age >= 18 && age <= 29 {
// 		fmt.Println("Ты маг")
// 	} else if age >= 30 && age <= 49 {
// 		fmt.Println("Ты волшебник")
// 	} else {
// 		fmt.Println("Ты архимаг")
// 	}
// }

func PrintChetnye() {
	for i := 1; i <= 10; i++ {
		if i%2== 0 {
			fmt.Println(i, "четное")
		} else {
		}
	}
}