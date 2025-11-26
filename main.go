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
	var compNum int

	reader := bufio.NewReader(os.Stdin)
	numbers := make([]int, 10)

	compNum = rand.Intn(100) + 1
	fmt.Println("Вводите числа по одному (для выхода введите 'exit'):")

	for i := 0; i < 10; i++ {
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

		numbers = append(numbers, number)

		if number == compNum {
			fmt.Printf("Поздравляем! Угадал с %d-й попытки", i)
			break
		} else if number < compNum {
			fmt.Println("Больше")
		} else if number > compNum {
			fmt.Println("Меньше")
		}
	}
}
