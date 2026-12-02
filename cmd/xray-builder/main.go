package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"xray-builder/internal/models"
	"xray-builder/internal/subcommands"

	"github.com/alexflint/go-arg"
)

const usageExitCode = 2

var errInvalidArguments = errors.New("invalid arguments")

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

	switch {
	case args.Setup != nil:
		return subcommands.Setup(ctx, args)
	case args.UserList != nil:
		return subcommands.ListClients(args)
	case args.Add != nil:
		return subcommands.AddClient(ctx, args)
	case args.Remove != nil:
		return subcommands.RemoveClient(ctx, args)
	case args.Disable != nil:
		return subcommands.ToggleClientEnabled(ctx, args, false)
	case args.Enable != nil:
		return subcommands.ToggleClientEnabled(ctx, args, true)
	case args.Share != nil:
		return subcommands.Share(ctx, args)
	default:
		argParser.WriteHelp(log.Writer())

		return errors.New("unknown cmd")
	}
}
