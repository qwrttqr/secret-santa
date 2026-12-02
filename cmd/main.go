package main

import (
	"bufio"
	"fmt"
	"os"
	"secret-santa/assignments"
	"secret-santa/keys"
	"strings"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	input := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Тайный санта!!!")
		fmt.Println("1. Сгенерировать пару ключей")
		fmt.Println("2. Добавить участников и получить их зашифронные сообщения")
		fmt.Println("3. Расшифровать назначение")
		fmt.Println("0. Выход")
		fmt.Print("> ")

		if !input.Scan() {
			return input.Err()
		}

		switch strings.TrimSpace(input.Text()) {
		case "1":
			if err := keys.GenerateKeys(); err != nil {
				fmt.Fprintf(os.Stderr, "Не удалось сгенерировать ключи: %v\n", err)
			}
		case "2":
			rows, err := assignments.GetUserNamesAndGeneratePairs(input)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Не удалось сгенерировать пары: %v\n", err)
				continue
			}
			fmt.Println("Участники и их сообщения:")
			for _, row := range rows {
				fmt.Printf("%s\n%s\n+++++++++\n", row.Giver, row.CipherText)
			}

		case "3":
			if err := decryptAssignment(input); err != nil {
				fmt.Fprintf(os.Stderr, "Не удалось расшифровать назначение: %v\n", err)
			}
		case "0":
			return nil
		default:
			fmt.Println("Выберите 0, 1, 2 или 3.")
		}
	}
}

func decryptAssignment(input *bufio.Scanner) error {
	fmt.Print("Шифротекст: ")
	if !input.Scan() {
		return input.Err()
	}
	ciphertext := input.Text()

	fmt.Print("Секретный ключ: ")
	if !input.Scan() {
		return input.Err()
	}
	assignment, err := keys.DecryptAssignment(ciphertext, input.Text())
	if err != nil {
		return err
	}
	fmt.Printf("Вы дарите подарок: %s\n", assignment)
	return nil
}
