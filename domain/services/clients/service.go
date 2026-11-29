package impl

import (
	"context"
	"fmt"

	"xray-builder/domain/services/osservice"
	"xray-builder/internal"
	"xray-builder/models"
)

type ClientCfgServiceImpl struct {
	svc              osservice.OsService
	configsDirectory string
}

func (b *ClientCfgServiceImpl) CreateClient(ctx context.Context, comment, network string) (*models.Client, error) {
	shortId, err := b.svc.GenerateShortId(ctx)
	if err != nil {
		return nil, fmt.Errorf("b.svc.GenerateShortId: %w", err)
	}

	return models.NewClient(*shortId, comment, network), nil
}

func (b *ClientCfgServiceImpl) CreateClientConfig(
	ctx context.Context,
	serverName string,
	client *models.Client,
	keyPair *models.KeyPair,
	serverStreamSettings *models.StreamSettingsObject,
) (*models.ClientConfig, error) {
	clientConfig := models.ClientConfig{}
	err := internal.ReadJson(b.configsDirectory+"/client.template.json", &clientConfig)
	if err != nil {
		return nil, fmt.Errorf("internal.ReadJson: %w", err)
	}
	serverAddr, _ := b.svc.GetServerAddr(ctx)
	first := clientConfig.FirstOutbound()

	flow := "xtls-rprx-vision"
	if serverStreamSettings.Network == "xhttp" {
		flow = ""
	}

	vnext := make([]models.ClientVnext, 1)
	vnext[0] = models.ClientVnext{
		Address: serverAddr,
		Port:    443, //nolint:mnd
		Users: []models.ClientUser{
			{
				Id:         client.Id,
				Flow:       flow,
				Encryption: "none",
				Comment:    client.Comment,
			},
		},
	}
	first.Settings.Vnext = vnext
	first.StreamSettings.Network = serverStreamSettings.Network
	first.StreamSettings.RealitySettings.ShortID = client.ShortId
	first.StreamSettings.RealitySettings.ServerName = serverName
	first.StreamSettings.RealitySettings.PublicKey = keyPair.Pub

	if serverStreamSettings.XhttpSettings != nil {
		first.StreamSettings.XhttpSettings = &models.XhttpSettingsObject{
			Path: serverStreamSettings.XhttpSettings.Path,
		}
	}

	return &clientConfig, nil
}

func New(svc osservice.OsService) *ClientCfgServiceImpl {
	return &ClientCfgServiceImpl{
		svc:              svc,
		configsDirectory: internal.ResolveConfigPath(),
	}
}
