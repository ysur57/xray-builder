package subcommands

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"xray-builder/internal/linux"
	"xray-builder/internal/models"
	"xray-builder/internal/servercfg"

	"github.com/samber/lo"
	"github.com/skip2/go-qrcode"
)

func Share( //revive:disable-line:cognitive-complexity,cyclomatic
	args models.Args,
) error {
	if args.Share == nil {
		return errors.New("share is required")
	}
	host := linux.NewLinuxHost(
		args.XrayConfigPath,
		args.XrayKeypairPath,
		args.Verbose,
	)
	serverConfig, err := host.ReadConfig()
	if err != nil {
		return fmt.Errorf("host.ReadConfig: %w", err)
	}
	if len(serverConfig.Inbounds) == 0 {
		return errors.New("server config has no inbounds")
	}

	client, err := serverConfig.GetUser(args.User)
	if err != nil {
		return fmt.Errorf("cfg.GetUser: %w", err)
	}

	var dest *models.Address
	if !lo.IsEmpty(args.Share.Dest) {
		parsedDest, parseErr := models.NewAddressFromString(args.Share.Dest)
		if parseErr != nil {
			return fmt.Errorf("url.Parse: %w", parseErr)
		}
		dest = &parsedDest
	}

	clientConfig, err := host.CreateClientConfig(client, serverConfig.FirstInbound(), dest)
	if err != nil {
		return fmt.Errorf("host.CreateClientConfig: %w", err)
	}

	switch args.Share.Format {
	case "link", "qr":
		err := renderClientAsText(args.Share, clientConfig, serverConfig, client)
		if err != nil {
			return fmt.Errorf("renderClientsAsText: %w", err)
		}
	case "json":
		err := renderClientAsJson(clientConfig)
		if err != nil {
			return fmt.Errorf("renderClientAsJson: %w", err)
		}
	default:
		return fmt.Errorf("unknown type: %s", args.Share.Format)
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
		err := renderString(link.String())
		if err != nil {
			return fmt.Errorf("qr.RenderString: %w", err)
		}

		return nil
	}
	fmt.Println(link.String())

	return nil
}

func renderClientAsJson(config *servercfg.ClientConfig) error {
	result, err := json.MarshalIndent(config, "", "    ")
	if err != nil {
		return fmt.Errorf("json.MarshalIndent: %w", err)
	}
	fmt.Println(string(result))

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

// renderString print qr in stdout.
func renderString(s string) error {
	q, err := qrcode.New(s, qrcode.Medium)
	if err != nil {
		return fmt.Errorf("qrcode.New: %w", err)
	}
	fmt.Println(q.ToSmallString(false))

	return nil
}
