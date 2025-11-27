package main

import (
	"fmt"
	"math/rand"
)

func main() {

	var x int
	x = rand.Intn(100)
	var done bool
	for i := 0; i < 10; i++ {
		fmt.Println("Введите число")
		var inputVal int

		fmt.Scan(&inputVal)

		if inputVal == x {
			fmt.Println("Вы угадали число!")
			fmt.Printf("Количество попыток: %d", i)
			done = true
			break
		}
		if inputVal != x {
			if inputVal > x {
				fmt.Println("Ваше число больше загаданного")
			} else {
				fmt.Println("Ваше число меньше загаданного")
			}
		}
	}
	if done == false {
		fmt.Println("Вы не угадали число за 10 попыток!")
	}
}
