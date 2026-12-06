package subcommands

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"xray-builder/internal/linux"
	"xray-builder/internal/models"
)

func RemoveClient( //revive:disable-line:cognitive-complexity
	ctx context.Context,
	args models.Args,
) error {
	if args.Remove == nil {
		return errors.New("remove is required")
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

	cfg, err := host.ReadConfig()
	if err != nil {
		return fmt.Errorf("host.ReadConfig: %w", err)
	}

	user, err := cfg.RemoveUser(args.User)
	if err != nil {
		return fmt.Errorf("cfg.RemoveUser: %w", err)
	}

	if args.DryRun {
		fmt.Printf("would remove user %q\n", args.User)

		return nil
	}

	err = host.ApplyServerConfig(ctx, cfg, args)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	userJson, err := json.MarshalIndent(user, "", "    ")
	if err != nil {
		return fmt.Errorf("json.MarshalIndent: %w", err)
	}

	fmt.Println(string(userJson))

	return nil
}
