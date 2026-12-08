package subcommands

import (
	"context"
	"errors"
	"fmt"

	"xray-builder/internal/linux"
	"xray-builder/internal/models"

	"github.com/samber/lo"
)

func Setup( //revive:disable-line:cognitive-complexity
	ctx context.Context,
	args models.Args,
) error {
	if args.Setup == nil {
		return errors.New("setup is required")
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

	const defaultConfigPath = "server.template.json"
	templateConfigPath, _ := lo.Coalesce(args.Setup.Template, defaultConfigPath)
	cfg, err := linux.NewEmptyConfig(templateConfigPath)
	if err != nil {
		return fmt.Errorf("models.NewEmptyConfig: %w", err)
	}
	if args.DryRun {
		fmt.Printf("would configure Xray for destination %q\n", args.Setup.Destination)

		return nil
	}

	cfg.FirstInbound().Port = args.Setup.Port

	keyPair, err := host.GenerateKeyPair(ctx)
	if err != nil {
		return fmt.Errorf("host.GenerateKeyPair: %w", err)
	}

	err = host.SaveKeyPair(keyPair)
	if err != nil {
		return fmt.Errorf("osService.SaveKeyPair: %w", err)
	}

	cfg.SetupServer(keyPair, args.Setup.Destination)
	err = host.ApplyServerConfig(ctx, cfg, args)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	return nil
}
