package assignments

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"math/rand"
	"strings"

	"filippo.io/age"
)

func generatePairs(userIds []int) map[int]int {
	n := len(userIds)
	pairs := make(map[int]int, n)

	if n < 2 {
		return pairs
	}

	rand.Shuffle(n, func(i, j int) {
		userIds[i], userIds[j] = userIds[j], userIds[i]
	})

	for i, v := range userIds {
		pairs[v] = userIds[(i+1)%n]
	}
	return pairs
}

type EncryptedAssignment struct {
	Giver      string
	CipherText string
}

func GetUserNamesAndGeneratePairs(input *bufio.Scanner) ([]EncryptedAssignment, error) {
	type participant struct {
		name      string
		publicKey *age.HybridRecipient
	}
	var users []participant

	for {
		fmt.Print("Имя учатника (Enter - закончить): ")
		if !input.Scan() {
			if err := input.Err(); err != nil {
				return nil, err
			}
			break
		}
		name := strings.TrimSpace(input.Text())
		if name == "" {
			break
		}

		fmt.Print("Публичный ключ: ")
		if !input.Scan() {
			if err := input.Err(); err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("public key for %q not entered", name)
		}

		publicKey, err := age.ParseHybridRecipient(strings.TrimSpace(input.Text()))
		if err != nil {
			return nil, fmt.Errorf("incorrect public key for %q", name)
		}
		users = append(users, participant{name: name, publicKey: publicKey})
	}

	if len(users) < 2 {
		return nil, fmt.Errorf("at least 2 participants needed")
	}

	ids := make([]int, len(users))

	for i := range users {
		ids[i] = i
	}

	pairs := generatePairs(ids)

	rows := make([]EncryptedAssignment, 0, len(users))
	for giverID, giver := range users {
		receiver := users[pairs[giverID]]
		encrypted, err := age.EncryptReader(strings.NewReader(receiver.name), giver.publicKey)
		if err != nil {
			return nil, fmt.Errorf("unable to encrypt receiver: %w", err)
		}

		ciphertext, err := io.ReadAll(encrypted)
		if err != nil {
			return nil, fmt.Errorf("unable to get cyphertext %q: %w", giver.name, err)
		}

		rows = append(rows, EncryptedAssignment{Giver: giver.name,
			CipherText: base64.StdEncoding.EncodeToString(ciphertext)})
	}

	return rows, nil
}
