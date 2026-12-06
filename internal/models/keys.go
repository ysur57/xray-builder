package models

type KeyPair struct {
	Public  string `json:"pub"`
	Private string `json:"private"`
}

func NewKeyPair(pub, private string) *KeyPair {
	return &KeyPair{
		Public:  pub,
		Private: private,
	}
}
