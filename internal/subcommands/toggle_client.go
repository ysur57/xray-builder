package subcommands

import (
	"context"
	"errors"
	"fmt"

	"xray-builder/internal/linux"
	"xray-builder/internal/models"
)

func ToggleClientEnabled( //revive:disable-line:flag-parameter,cognitive-complexity,cyclomatic
	ctx context.Context,
	args models.Args,
	isEnabled bool,
) error {
	if args.Enable == nil && args.Disable == nil {
		return errors.New("enable or disable is required")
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
		return fmt.Errorf("host.ReadConfig: %w", err)
	}

	_, err = cfg.ToggleUserEnabled(comment, isEnabled)
	if err != nil {
		return fmt.Errorf("cfg.ToggleUserEnabled: %w", err)
	}
	if args.DryRun {
		action := "disable"
		if isEnabled {
			action = "enable"
		}
		fmt.Printf("would %s user %q\n", action, comment)

		return nil
	}

	err = host.ApplyServerConfig(ctx, cfg, args)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	return nil
}
