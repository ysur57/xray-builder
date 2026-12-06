package models

import (
	"fmt"
	"strconv"
	"strings"
)

type Address struct {
	Port *int
	Host string
}

const expectedPartsMinCount = 1

func NewAddressFromString(s string) (Address, error) {
	parts := strings.Split(s, ":")
	if len(parts) < expectedPartsMinCount {
		return Address{}, fmt.Errorf("invalid address: %s", s)
	}
	host := parts[0]

	var port *int
	if len(parts) > expectedPartsMinCount {
		intPort, err := strconv.Atoi(parts[1])
		if err != nil {
			return Address{}, fmt.Errorf("invalid port: %s", parts[1])
		}
		port = &intPort
	}

	return Address{
		Host: host,
		Port: port,
	}, nil
}
