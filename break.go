package main

import "fmt"

func breakAOut(){
	// for i := 1; i <= 20; i ++{
	// 	if i%2 == 0 {
	// 		continue
	// 	}
	// 	if i >= 12{
	// 		break
	// 	}
	// 	fmt.Println(i, "нечетное")
	// }
	 for i := 1; i <= 20; i++ {
        if i == 7 {
            continue
        }
        fmt.Println(i)
    }
}