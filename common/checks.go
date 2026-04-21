package common

import (
	"fmt"
	"os"
)

// Checks the initial argument for a sandbox deployment
func CheckOrigin(args []string) {
	if len(args) < 1 {
		fmt.Println("This command requires the MongoDB version (x.xx[.xx]) as argument ")
		os.Exit(1)
	}
	if len(args) > 1 {
		fmt.Println("Extra argument detected. This command requires only the MongoDB version (x.xx[.xx]) as argument ")
		os.Exit(1)
	}

}
