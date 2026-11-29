package linux

import (
	"context"
	"fmt"
	"os/user"

	"xray-builder/domain/commands"
	"xray-builder/internal"
	"xray-builder/models"
)

type LinuxOsService struct {
	executor        commands.CmdExecutor
	XrayConfigPath  string
	XrayKeypairPath string
}

func (s *LinuxOsService) GenerateKeyPair(ctx context.Context) (*models.KeyPair, error) {
	keyPair, err := s.executor.GenerateKeyPair(ctx)
	if err != nil {
		return keyPair, fmt.Errorf("s.executor.GenerateKeyPair: %w", err)
	}

	return keyPair, nil
}

func (s *LinuxOsService) GetServerAddr(ctx context.Context) (string, error) {
	addr, err := s.executor.GetServerAddr(ctx)

	return internal.DerefString(addr), err
}

func (s *LinuxOsService) GenerateShortId(ctx context.Context) (*string, error) {
	shortID, err := s.executor.GenerateShortId(ctx)
	if err != nil {
		return shortID, fmt.Errorf("s.executor.GenerateShortId: %w", err)
	}

	return shortID, nil
}

func (s *LinuxOsService) WriteServerConfig(serverConfig *models.ServerConfig) error {
	err := internal.WriteToFile(s.XrayConfigPath, &serverConfig)
	if err != nil {
		return fmt.Errorf("internal.WriteToFile: %w", err)
	}

	return nil
}

func (s *LinuxOsService) SaveKeyPair(pair *models.KeyPair) error {
	err := internal.WriteToFile(s.XrayKeypairPath, &pair)
	if err != nil {
		return fmt.Errorf("internal.WriteToFile: %w", err)
	}

	return nil
}

func (s *LinuxOsService) RestartXray(ctx context.Context) error {
	err := s.executor.RestartXray(ctx)
	if err != nil {
		return fmt.Errorf("s.executor.RestartXray: %w", err)
	}

	return nil
}

func (s *LinuxOsService) IsSuperUser() (bool, error) { //revive:disable:unused-receiver
	currentUser, err := user.Current()
	if err != nil {
		return false, fmt.Errorf("os/user.Current: %w", err)
	}

	return currentUser.Username == "root", nil
}

func New(xrayConfigPath, xrayKeypairPath string, executor commands.CmdExecutor) *LinuxOsService {
	return &LinuxOsService{
		XrayConfigPath:  xrayConfigPath,
		XrayKeypairPath: xrayKeypairPath,
		executor:        executor,
	}
}
