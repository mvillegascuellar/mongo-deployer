package defaults

import (
	"os"
	"path"
)

var (
	homeDir           string = os.Getenv("HOME")
	SandboxHome       string = path.Join(homeDir, "sandboxes")
	SandboxBinary     string = path.Join(homeDir, "opt", "mongodb")
	CustomSandboxHome string = ""
)
