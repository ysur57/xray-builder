package models

import (
	"errors"
	"strings"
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
	Format string `arg:"-f,--format" default:"link"                                                help:"qr | json | link"` //revive:disable-line:line-length-limit
	Dest   string `arg:"-d,--dest"   help:"endpoint clients dial: host or host:port (default 443)"`
}

type SetupArgs struct {
	Destination string `arg:"-d,--destination,required" help:"destination and serverName in xray server config" placeholder:"rkn.gov.ru/"` //revive:disable-line:line-length-limit
	Template    string `arg:"-t,--template"             help:"template to build the server with"`                                          //revive:disable-line:line-length-limit
	Port        int    `arg:"-p,--port"                 default:"443"                                           help:"port to listen on"`
}

var (
	ErrMissingSubcommand      = errors.New("a subcommand is required")
	ErrUserIsRequired         = errors.New("--user is required for this command")
	ErrInvalidShareFormat     = errors.New("--format must be link, json, or qr")
	ErrInvalidDest            = errors.New("--dest must be a valid URL")
	ErrInvalidPort            = errors.New("--port must be between 1 and 65535")
	ErrDryRunRequiresMutation = errors.New("--dry-run and --no-restart require a modifying command")
)

func (a *Args) Validate() error { //revive:disable-line:cognitive-complexity,cyclomatic
	isUserCmd := a.Add != nil || a.Remove != nil || a.Enable != nil || a.Disable != nil || a.Share != nil
	if !isUserCmd && a.Setup == nil && a.UserList == nil {
		return ErrMissingSubcommand
	}

	if isUserCmd && strings.TrimSpace(a.User) == "" {
		return ErrUserIsRequired
	}

	if a.Share != nil && a.Share.Format != "link" && a.Share.Format != "json" && a.Share.Format != "qr" {
		return ErrInvalidShareFormat
	}

	if a.Share != nil && a.Share.Dest != "" {
		_, err := NewAddressFromString(a.Share.Dest)
		if err != nil {
			return ErrInvalidDest
		}
	}

	if (a.DryRun || a.NoRestart) && (a.UserList != nil || a.Share != nil) {
		return ErrDryRunRequiresMutation
	}

	if a.Setup != nil && (a.Setup.Port < 1 || a.Setup.Port > 65535) {
		return ErrInvalidPort
	}

	return nil
}

func (*Args) Description() string {
	return "Configure xray-core and manage users.\nhttps://github.com/ysur57/xray-builder\n"
}
