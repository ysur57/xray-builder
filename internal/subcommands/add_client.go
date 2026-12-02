package subcommands

import (
	"context"
	"errors"
	"fmt"

	"xray-builder/internal/linux"
	"xray-builder/internal/models"
	"xray-builder/internal/servercfg"
)

func AddClient( //revive:disable-line:cognitive-complexity,cyclomatic
	ctx context.Context,
	args models.Args,
) error {
	if args.Add == nil {
		return errors.New("add is required")
	}

	host := linux.NewLinuxHost(
		args.XrayConfigPath,
		args.XrayKeypairPath,
		args.Verbose,
	)
	isSuperUser, err := host.IsSuperUser()
	if !isSuperUser && !args.DryRun {
		sudoMaybeRequired()
	}
	if err != nil {
		return fmt.Errorf("host.IsSuperUser: %w", err)
	}

	comment := args.User

	cfg, err := host.ReadConfig()
	if err != nil {
		return fmt.Errorf("models.ReadConfig: %w", err)
	}

	_, err = cfg.GetUser(comment)
	if err == nil {
		return fmt.Errorf("user already exists: %q", comment)
	}
	if !errors.Is(err, servercfg.ErrUserNotFound) {
		return fmt.Errorf("cfg.GetUser: %w", err)
	}

	if args.DryRun {
		fmt.Printf("would add user %q\n", comment)

		return nil
	}

	network := cfg.FirstInbound().StreamSettings.Network
	client, err := host.CreateClient(ctx, comment, network)
	if err != nil {
		return fmt.Errorf("clientService.CreateClient: %w", err)
	}
	cfg.AppendClient(client)

	err = host.ApplyServerConfig(ctx, cfg, args)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	if args.NoRestart {
		fmt.Println("config saved")
	} else {
		fmt.Println("xray restarted")
	}

	return nil
}
