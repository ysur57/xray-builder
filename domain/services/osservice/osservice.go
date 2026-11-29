package osservice

import (
	"context"

	"xray-builder/models"
)

type OsService interface {
	GenerateKeyPair(ctx context.Context) (*models.KeyPair, error)
	GetServerAddr(ctx context.Context) (string, error)
	GenerateShortId(ctx context.Context) (*string, error)
	WriteServerConfig(serverConfig *models.ServerConfig) error
	SaveKeyPair(pair *models.KeyPair) error
	RestartXray(ctx context.Context) error
	IsSuperUser() (bool, error)
}
