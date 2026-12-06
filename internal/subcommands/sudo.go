package subcommands

import (
	"fmt"
	"os"
)

func sudoMaybeRequired() {
	fmt.Fprintln(os.Stderr, "You may need to run this command with sudo.")
}
