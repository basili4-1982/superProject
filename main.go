package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
)

func main() {
	correctNumber := rand.Intn(100)
	var counter int

	reader := bufio.NewReader(os.Stdin)
	numbers := make([]int, 0)

	fmt.Println("Вводите числа по одному (для выхода введите 'exit'):")

	for {
		fmt.Print("Введите число: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "exit" {
			break
		}

		number, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Ошибка: введите корректное число или 'exit' для выхода")
			continue
		}

		if number < correctNumber {
			fmt.Println("greater")
			counter++
		} else if number > correctNumber {
			fmt.Println("less")
			counter++
		} else if number == correctNumber {
			fmt.Println("You've guessed the right number!", correctNumber)
			fmt.Println("You've spend ", counter+1, " tries on it")
		}
		if counter == 10 {
			fmt.Println("You've spend all of your tries, the right number was ", correctNumber)
			break
		}

		numbers = append(numbers, number)
		fmt.Printf("Добавлено число: %d\n", number)

	}

	fmt.Printf("Все введенные числа: %v\n", numbers)
}
