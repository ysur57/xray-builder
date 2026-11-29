package models

import (
	"errors"
	"strings"

	"github.com/samber/lo"
)

type MutationArgs struct {
	DryRun    bool `arg:"--dry-run"    help:"preview a change without writing files or restarting Xray"`
	NoRestart bool `arg:"--no-restart" help:"save changes without restarting Xray"`
}

type Args struct {
	MutationArgs

	UserList        *UsersArgs `arg:"subcommand:users"   help:"list users"`
	Setup           *SetupArgs `arg:"subcommand:setup"   help:"install xray and generate configs"`
	Add             *struct{}  `arg:"subcommand:add"     help:"add user to xray config"`
	Remove          *struct{}  `arg:"subcommand:remove"`
	Enable          *struct{}  `arg:"subcommand:enable"`
	Disable         *struct{}  `arg:"subcommand:disable"`
	Share           *ShareArgs `arg:"subcommand:share"`
	XrayConfigPath  string     `arg:"--config"           default:"/usr/local/etc/xray/config.json"`
	XrayKeypairPath string     `arg:"--keypair"          default:"/usr/local/etc/xray/keypair.json"`
	User            string     `arg:"-u,--user"          help:"Id or comment of the user."`
	Verbose         bool       `arg:"-v,--verbose"`
}

type UsersArgs struct {
	JSON bool `arg:"--json" help:"output user IDs, names, and enabled state as JSON"`
}

type ShareArgs struct {
	Format string `arg:"-f,--format" default:"link" help:"qr | json | link"`
}

type SetupArgs struct {
	Destination string `arg:"-d,--destination,required" help:"destination and serverName in xray server config" placeholder:"rkn.gov.ru/"` //revive:disable-line:line-length-limit
}

func (a *Args) Validate() error { //revive:disable-line:cognitive-complexity,cyclomatic
	cmds := []any{a.Setup, a.UserList, a.Add, a.Remove, a.Enable, a.Disable, a.Share}
	if len(lo.Filter(cmds, func(item any, _ int) bool { return item == nil })) > 0 {
		return errors.New("a subcommand is required")
	}

	isUserCmd := (a.Add != nil || a.Remove != nil || a.Enable != nil || a.Disable != nil || a.Share != nil)
	if isUserCmd && strings.TrimSpace(a.User) == "" {
		return errors.New("--user is required for this command")
	}

	if a.Share != nil && a.Share.Format != "link" && a.Share.Format != "json" && a.Share.Format != "qr" {
		return errors.New("--format must be link, json, or qr")
	}

	if (a.DryRun || a.NoRestart) && (a.UserList != nil || a.Share != nil) {
		return errors.New("--dry-run and --no-restart require a modifying command")
	}

	return nil
}

func (*Args) Description() string {
	return "Configure xray-core and manage users.\nhttps://github.com/ysur57/xray-builder\n"
}
