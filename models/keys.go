package models

type KeyPair struct {
	Public  string
	Private string
}

func NewKeyPair(pub, private string) *KeyPair {
	return &KeyPair{
		Public:  pub,
		Private: private,
	}
}
