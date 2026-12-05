package models

import (
	"fmt"
	"strconv"
	"strings"
)

type Address struct {
	Host string
	Port int
}

const expectedPartsCount = 2

func NewAddressFromString(s string) (*Address, error) {
	parts := strings.Split(s, ":")
	if len(parts) != expectedPartsCount {
		return nil, fmt.Errorf("invalid address: %s", s)
	}
	host := parts[0]
	port, err := strconv.Atoi(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid port: %s", parts[1])
	}

	return &Address{
		Host: host,
		Port: port,
	}, nil
}
