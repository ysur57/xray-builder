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

	"xray-builder/internal/linux"
	"xray-builder/internal/servercfg"
	"xray-builder/models"

	"github.com/alexflint/go-arg"
	"github.com/samber/lo"
	"github.com/skip2/go-qrcode"
)

const usageExitCode = 2

var errInvalidArguments = errors.New("invalid arguments")

func sudoMaybeRequired() {
	fmt.Fprintln(os.Stderr, "You may need to run this command with sudo.")
}

func renderUsage(parser *arg.Parser, err error) {
	parser.WriteUsage(os.Stderr)
	fmt.Fprintln(os.Stderr, "error:", err)
}

func main() {
	err := run()
	if errors.Is(err, errInvalidArguments) {
		os.Exit(usageExitCode)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error { //revive:disable-line:cognitive-complexity,cyclomatic,function-length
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

			return nil
		}
		renderUsage(argParser, err)

		return errInvalidArguments
	}

	err = args.Validate()
	if err != nil {
		renderUsage(argParser, err)

		return errInvalidArguments
	}

	host := linux.NewLinuxHost(
		args.XrayConfigPath,
		args.XrayKeypairPath,
		args.Verbose,
	)
	isSuperUser, err := host.IsSuperUser()
	if err != nil {
		return fmt.Errorf("osService.IsSuperUser: %w", err)
	}

	if args.Setup != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := Setup(ctx, host, args.Setup, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.UserList != nil {
		err := ListClients(host, args.UserList)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Add != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := AddClient(ctx, host, args.User, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Remove != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := RemoveClient(ctx, host, args.User, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Disable != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := ToggleClientEnabled(ctx, host, args.User, false, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Enable != nil {
		if !isSuperUser && !args.DryRun {
			sudoMaybeRequired()
		}

		err := ToggleClientEnabled(ctx, host, args.User, true, &args.MutationArgs)
		if err != nil {
			return err
		}

		return nil
	}

	if args.Share != nil {
		err := Share(ctx, host, args.User, args.Share)
		if err != nil {
			return err
		}

		return nil
	}

	argParser.WriteHelp(log.Writer())

	return errors.New("unknown cmd")
}

func Share( //revive:disable-line:cognitive-complexity
	ctx context.Context,
	host *linux.LinuxHost,
	comment string,
	args *models.ShareArgs,
) error {
	serverConfig, err := host.ReadConfig()
	if err != nil {
		return fmt.Errorf("host.ReadConfig: %w", err)
	}

	client, err := serverConfig.GetUser(comment)
	if err != nil {
		return fmt.Errorf("cfg.GetUser: %w", err)
	}

	keyPair, err := host.ReadKeyPair()
	if err != nil {
		return fmt.Errorf("host.ReadKeyPair: %w", err)
	}

	clientConfig, err := host.CreateClientConfig(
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
		err := renderClientAsText(args, clientConfig, serverConfig, client)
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

func renderClientAsText(
	args *models.ShareArgs,
	clientCfg *servercfg.ClientConfig,
	serverCfg *servercfg.ServerConfig,
	client servercfg.Client,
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

func renderClientAsJson(config *servercfg.ServerConfig) error {
	result, err := json.MarshalIndent(config, "", "    ")
	if err != nil {
		return fmt.Errorf("json.MarshalIndent: %w", err)
	}
	fmt.Println(string(result))

	return nil
}

func Setup(
	ctx context.Context,
	host *linux.LinuxHost,
	args *models.SetupArgs,
	options *models.MutationArgs,
) error {
	cfg, err := linux.NewEmptyConfig()
	if err != nil {
		return fmt.Errorf("models.NewEmptyConfig: %w", err)
	}
	if options.DryRun {
		fmt.Printf("would configure Xray for destination %q\n", args.Destination)

		return nil
	}

	keyPair, err := host.GenerateKeyPair(ctx)
	if err != nil {
		return fmt.Errorf("osService.GenerateKeyPair: %w", err)
	}

	err = host.SaveKeyPair(keyPair)
	if err != nil {
		return fmt.Errorf("osService.SaveKeyPair: %w", err)
	}

	cfg.SetupServer(keyPair, args.Destination)
	err = host.ApplyServerConfig(ctx, cfg, options)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	return nil
}

func AddClient(
	ctx context.Context,
	host *linux.LinuxHost,
	comment string,
	options *models.MutationArgs,
) error {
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

	if options.DryRun {
		fmt.Printf("would add user %q\n", comment)

		return nil
	}

	network := cfg.FirstInbound().StreamSettings.Network
	client, err := host.CreateClient(ctx, comment, network)
	if err != nil {
		return fmt.Errorf("clientService.CreateClient: %w", err)
	}
	cfg.AppendClient(client)

	err = host.ApplyServerConfig(ctx, cfg, options)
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

func ListClients(host *linux.LinuxHost, args *models.UsersArgs) error {
	cfg, err := host.ReadConfig()
	if err != nil {
		return fmt.Errorf("host.ReadConfig: %w", err)
	}

	err = renderClients(os.Stdout, cfg, args.JSON)
	if err != nil {
		return fmt.Errorf("writeClients: %w", err)
	}

	return nil
}

func renderClients(output io.Writer, cfg *servercfg.ServerConfig, asJSON bool) error { //revive:disable-line:flag-parameter,line-length-limit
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

	comments := lo.Map(users, func(u servercfg.Client, _ int) string { return u.Comment })
	_, err := fmt.Fprintln(output, strings.Join(comments, "\n"))
	if err != nil {
		return fmt.Errorf("couldn't write output %w", err)
	}

	return nil
}

func ToggleClientEnabled( //revive:disable-line:flag-parameter
	ctx context.Context,
	host *linux.LinuxHost,
	comment string,
	isEnabled bool,
	options *models.MutationArgs,
) error {
	cfg, err := host.ReadConfig()
	if err != nil {
		return fmt.Errorf("host.ReadConfig: %w", err)
	}

	_, err = cfg.ToggleUserEnabled(comment, isEnabled)
	if err != nil {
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

	err = host.ApplyServerConfig(ctx, cfg, options)
	if err != nil {
		return fmt.Errorf("applyServerConfig: %w", err)
	}

	return nil
}

func RemoveClient(
	ctx context.Context,
	host *linux.LinuxHost,
	comment string,
	options *models.MutationArgs,
) error {
	cfg, err := host.ReadConfig()
	if err != nil {
		return fmt.Errorf("host.ReadConfig: %w", err)
	}

	user, err := cfg.RemoveUser(comment)
	if err != nil {
		return fmt.Errorf("cfg.RemoveUser: %w", err)
	}

	if options.DryRun {
		fmt.Printf("would remove user %q\n", comment)

		return nil
	}

	err = host.ApplyServerConfig(ctx, cfg, options)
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

// RenderString print qr in stdout.
func RenderString(s string) error {
	q, err := qrcode.New(s, qrcode.Medium)
	if err != nil {
		return fmt.Errorf("qrcode.New: %w", err)
	}
	fmt.Println(q.ToSmallString(false))

	return nil
}
