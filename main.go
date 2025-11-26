package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"strconv"
)

const maxAttempts = 10

func main() {

	secret:= rand.Intn(100)

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Я загадал число от 1 до 100. Попробуй угадать!")
	fmt.Printf("У тебя %d попыток.\n", maxAttempts)

	

	attempts := 0 

	for attempts<maxAttempts{

		fmt.Printf("Попытка %d/%d. Твой ответ: ", attempts+1, maxAttempts)

		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)

		guess,err := strconv.Atoi(line) 
		if err != nil {
			fmt.Println("Введите число.")
			continue 
		}

if guess < 1 || guess > 100 {
			fmt.Println("Число должно быть от 1 до 100.")
			continue 
		}

		attempts++ 


		if guess < secret {
			fmt.Printf(" Больше. Осталось попыток: %d\n", maxAttempts-attempts)
		} else if guess > secret {
			fmt.Printf("Меньше. Осталось попыток: %d\n", maxAttempts-attempts)
		} else {
			fmt.Printf("Угадал! Это %d. Ты справился за %d попыток.\n", secret, attempts)
			return


	}

}


fmt.Printf("Попытки закончились! Я загадал число %d.\n", secret)


}