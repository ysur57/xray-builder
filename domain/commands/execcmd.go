package commands

import (
	"context"

	"xray-builder/models"
)

type CmdExecutor interface {
	GenerateKeyPair(ctx context.Context) (*models.KeyPair, error)
	GenerateShortId(ctx context.Context) (*string, error)
	GetServerAddr(ctx context.Context) (*string, error)
	RestartXray(ctx context.Context) error
}
