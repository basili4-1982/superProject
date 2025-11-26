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
	peremennaya := rand.Intn(100)

	reader := bufio.NewReader(os.Stdin)
	counter := 0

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

		counter++
		if counter >= 10 {
			fmt.Printf("Не угадал")
			break
		}
		if number == peremennaya {
			fmt.Printf("Угадал с попытки: %d\n", counter)
			break
		}
		if number < peremennaya {
			fmt.Printf("больше\n")
		} else {
			fmt.Printf("меньше\n")
		}

	}

}
