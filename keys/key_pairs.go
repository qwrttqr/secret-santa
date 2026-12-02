package keys

import (
	"fmt"

	"filippo.io/age"
)

func GenerateKeys() error {
	identity, err := age.GenerateHybridIdentity()
	if err != nil {
		return fmt.Errorf("generate age key pair: %w", err)
	}
	fmt.Printf("PUBLIC KEY:\n%s\n", identity.Recipient().String())
	fmt.Printf("SECRET KEY:\n%s\n", identity.String())
	return nil
}
