package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"

	"xray-builder/internal"
	"xray-builder/models"

	bashexecutor "xray-builder/domain/commands/bash"
	clientservice "xray-builder/domain/services/clients"
	"xray-builder/domain/services/osservice"
	linuxService "xray-builder/domain/services/osservice/linux" //nolint: revive // TODO: remove

	"github.com/alexflint/go-arg"
	"github.com/samber/lo"
	"github.com/skip2/go-qrcode"
)

func sudoMaybeRequired() {
	fmt.Fprintln(os.Stderr, "You may need to run this command with sudo.")
}

func renderUsage(parser *arg.Parser, err error) {
	parser.WriteUsage(os.Stderr)
	fmt.Fprintln(os.Stderr, "error:", err)
}

func main() {
	err := run()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run() error { //nolint: revive
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	var args models.Args
	argParser, err := arg.NewParser(arg.Config{}, &args)
	if err != nil {
		return fmt.Errorf("arg.NewParser: %w", err)
	}

	err = argParser.Parse(os.Args[1:])
	if err != nil {
		if errors.Is(err, arg.ErrHelp) {
			argParser.WriteHelp(os.Stdout)

			return fmt.Errorf("argParser.Parse: %w", err)
		}
		renderUsage(argParser, err)

		return fmt.Errorf("argParser.Parse: %w", err)
	}

	err = args.Validate()
	if err != nil {
		renderUsage(argParser, err)

		return fmt.Errorf("args.Validate: %w", err)
	}

	cmdExecutor := bashexecutor.New(args.Verbose)
	osService := linuxService.New(
		args.XrayConfigPath,
		args.XrayKeypairPath,
		cmdExecutor,
	)
	isSuperUser, err := osService.IsSuperUser()
	if err != nil {
		return fmt.Errorf("osService.IsSuperUser: %w", err)
	}

	if args.Setup != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := Setup(ctx, osService, args.Setup, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.UserList != nil {
		err := ListClients(osService, args.UserList)
		if err != nil {
			return err
		}

		return nil
	}

	if lo.IsEmpty(args.User) {
		argParser.WriteHelp(log.Writer())

		return nil
	}

	if args.Add != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := AddClient(ctx, osService, args.User, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Remove != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := RemoveClient(ctx, osService, args.User, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Disable != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := ToggleClientEnabled(ctx, osService, args.User, false, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Enable != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := ToggleClientEnabled(ctx, osService, args.User, true, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Share != nil {
		err := Share(ctx, osService, args.User, args.Share)
		if err != nil {
			return err
		}

		return nil
	}

	argParser.WriteHelp(log.Writer())

	return errors.New("unknown cmd")
}

func Share( //nolint:revive
	ctx context.Context,
	osService *linuxService.LinuxOsService,
	comment string,
	args *models.ShareArgs,
) error {
	serverConfig, err := models.ReadConfig(osService.XrayConfigPath)
	if err != nil {
		return fmt.Errorf("models.ReadConfig: %w", err)
	}

	client, err := serverConfig.GetUser(comment)
	if err != nil {
		return fmt.Errorf("cfg.GetUser: %w", err)
	}

	keyPair, err := models.ReadKeyPair(osService.XrayKeypairPath)
	if err != nil {
		return fmt.Errorf("models.ReadKeyPair: %w", err)
	}

	clientService := clientservice.New(osService)
	clientConfig, err := clientService.CreateClientConfig(
		ctx,
		serverConfig.ServerName(),
		client,
		keyPair,
		&serverConfig.FirstInbound().StreamSettings,
	)
	if err != nil {
		return fmt.Errorf("clientService.CreateClientConfig: %w", err)
	}

	switch args.Format {
	case "link", "qr":
		err := renderClientsAsText(args, clientConfig, serverConfig, client)
		if err != nil {
			return fmt.Errorf("renderClientsAsText: %w", err)
		}
	case "json":
		err := renderClientAsJson(serverConfig)
		if err != nil {
			return fmt.Errorf("renderClientAsJson: %w", err)
		}
	default:
		return fmt.Errorf("unknown type: %s", args.Format)
	}

	return nil
}

func renderClientsAsText(
	args *models.ShareArgs,
	clientCfg *models.ClientConfig,
	serverCfg *models.ServerConfig,
	client *models.Client,
) error {
	name, err := serverCfg.ReadName()
	if err != nil {
		return fmt.Errorf("cfg.ReadName: %w", err)
	}
	link := clientCfg.FirstOutbound().ShareLink(client.ShortId)
	if name != "" {
		link.Fragment = name
	}
	if args.Format == "qr" {
		err := RenderString(link.String())
		if err != nil {
			return fmt.Errorf("qr.RenderString: %w", err)
		}

		return nil
	}
	fmt.Println(link.String())

	return nil
}

func renderClientAsJson(config *models.ServerConfig) error {
	result, err := json.MarshalIndent(config, "", "    ")
	if err != nil {
		return fmt.Errorf("json.MarshalIndent: %w", err)
	}
	fmt.Println(string(result))

	return nil
}

func Setup(
	ctx context.Context,
	osService *linuxService.LinuxOsService,
	args *models.SetupArgs,
	options *models.MutationArgs,
) error {
	cfg, err := models.NewEmptyConfig(internal.ResolveConfigPath())
	if err != nil {
		return fmt.Errorf("models.NewEmptyConfig: %w", err)
	}
	if options.DryRun {
		fmt.Printf("would configure Xray for destination %q\n", args.Destination)

		return nil
	}

	keyPair, err := osService.GenerateKeyPair(ctx)
	if err != nil {
		return fmt.Errorf("osService.GenerateKeyPair: %w", err)
	}

	err = osService.SaveKeyPair(keyPair)
	if err != nil {
		return fmt.Errorf("osService.SaveKeyPair: %w", err)
	}

	cfg.SetupServer(keyPair, args.Destination)
	err = applyServerConfig(ctx, osService, cfg, options)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	return nil
}

func AddClient(
	ctx context.Context,
	osService *linuxService.LinuxOsService,
	comment string,
	options *models.MutationArgs,
) error {
	cfg, err := models.ReadConfig(osService.XrayConfigPath)
	if err != nil {
		return fmt.Errorf("models.ReadConfig: %w", err)
	}

	_, err = cfg.GetUser(comment)
	if err != nil {
		return fmt.Errorf("cfg.GetUser: %w", err)
	}

	if options.DryRun {
		fmt.Printf("would add user %q\n", comment)

		return nil
	}

	clientService := clientservice.New(osService)
	network := cfg.FirstInbound().StreamSettings.Network
	client, err := clientService.CreateClient(ctx, comment, network)
	if err != nil {
		return fmt.Errorf("clientService.CreateClient: %w", err)
	}
	cfg.AppendClient(client)

	err = applyServerConfig(ctx, osService, cfg, options)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	if options.NoRestart {
		fmt.Println("config saved")
	} else {
		fmt.Println("xray restarted")
	}

	return nil
}

func ListClients(osService *linuxService.LinuxOsService, args *models.UsersArgs) error {
	cfg, err := models.ReadConfig(osService.XrayConfigPath)
	if err != nil {
		return fmt.Errorf("models.ReadConfig: %w", err)
	}

	err = renderClients(os.Stdout, cfg, args.JSON)
	if err != nil {
		return fmt.Errorf("writeClients: %w", err)
	}

	return nil
}

func renderClients(output io.Writer, cfg *models.ServerConfig, asJSON bool) error { //nolint: revive
	if len(cfg.Inbounds) == 0 {
		return errors.New("server config has no inbounds")
	}
	users := cfg.FirstInbound().Settings.Clients
	if asJSON {
		type userInfo struct {
			ID      string `json:"id"`
			Name    string `json:"name"`
			Enabled bool   `json:"enabled"`
		}
		result := make([]userInfo, 0, len(users))
		for _, user := range users {
			result = append(result, userInfo{
				ID:      user.Id,
				Name:    user.Comment,
				Enabled: lo.Contains(cfg.FirstInbound().StreamSettings.RealitySettings.ShortIds, user.ShortId),
			})
		}
		err := json.NewEncoder(output).Encode(result)
		if err != nil {
			return fmt.Errorf("couldn't encode result: %w", err)
		}

		return nil
	}

	comments := lo.Map(users, func(u models.Client, _ int) string { return u.Comment })
	_, err := fmt.Fprintln(output, strings.Join(comments, "\n"))
	if err != nil {
		return fmt.Errorf("couldn't write output %w", err)
	}

	return nil
}

func ToggleClientEnabled( //nolint: revive
	ctx context.Context,
	osService *linuxService.LinuxOsService,
	comment string,
	isEnabled bool,
	options *models.MutationArgs,
) error {
	cfg, err := models.ReadConfig(osService.XrayConfigPath)
	if err != nil {
		return fmt.Errorf("models.ReadConfig: %w", err)
	}

	user, err := cfg.ToggleUserEnabled(comment, isEnabled)
	if user == nil {
		return fmt.Errorf("cfg.ToggleUserEnabled: %w", err)
	}
	if options.DryRun {
		action := "disable"
		if isEnabled {
			action = "enable"
		}
		fmt.Printf("would %s user %q\n", action, comment)

		return nil
	}

	err = applyServerConfig(ctx, osService, cfg, options)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	return nil
}

func RemoveClient(
	ctx context.Context,
	osService *linuxService.LinuxOsService,
	comment string,
	options *models.MutationArgs,
) error {
	cfg, err := models.ReadConfig(osService.XrayConfigPath)
	if err != nil {
		return fmt.Errorf("model.ReadConfig: %w", err)
	}

	user, err := cfg.RemoveUser(comment)
	if user != nil {
		return fmt.Errorf("cfg.RemoveUser: %w", err)
	}

	if options.DryRun {
		fmt.Printf("would remove user %q\n", comment)

		return nil
	}

	err = applyServerConfig(ctx, osService, cfg, options)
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

func applyServerConfig(
	ctx context.Context,
	service osservice.OsService,
	cfg *models.ServerConfig,
	options *models.MutationArgs,
) error {
	if options.DryRun {
		return nil
	}
	err := service.WriteServerConfig(cfg)
	if err != nil {
		return fmt.Errorf("write server config: %w", err)
	}
	if !options.NoRestart {
		err := service.RestartXray(ctx)
		if err != nil {
			return fmt.Errorf("server config saved, but Xray restart failed: %w", err)
		}
	}

	return nil
}

// RenderString print qr in stdout.
func RenderString(s string) error {
	q, err := qrcode.New(s, qrcode.Medium)
	if err != nil {
		return fmt.Errorf("qrcode.New: %w", err)
	}
	fmt.Println(q.ToSmallString(false))

	return nil
}
