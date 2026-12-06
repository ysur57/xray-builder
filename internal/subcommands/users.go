package subcommands

import (
	"errors"
	"fmt"
	"os"

	"xray-builder/internal/linux"
	"xray-builder/internal/models"
)

func ListClients(args models.Args) error {
	if args.UserList == nil {
		return errors.New("users is required")
	}
	host := linux.NewLinuxHost(
		args.XrayConfigPath,
		args.XrayKeypairPath,
		args.Verbose,
	)
	cfg, err := host.ReadConfig()
	if err != nil {
		return fmt.Errorf("host.ReadConfig: %w", err)
	}

	err = renderClients(os.Stdout, cfg, args.UserList.JSON)
	if err != nil {
		return fmt.Errorf("writeClients: %w", err)
	}

	return nil
}
