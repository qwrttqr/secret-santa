package models

type PublicKey string
type SecretKey string

type EncryptedAssignment struct {
	Giver      string
	CipherText string
}

type Participant struct {
	Username  string
	PublicKey PublicKey
}
