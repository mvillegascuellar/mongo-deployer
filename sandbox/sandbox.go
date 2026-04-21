package sandbox

import (
	"os"
	"path"

	"github.com/mvillegascuellar/mongo-deployer/globals"
)

type SandboxDef struct {
	SandboxDir       string
	SandboxBaseDir   string
	DbVersion        string
	SandboxBinaryDir string
	DbPort           string
}

func createStandaloneSandbox(sandboxDef SandboxDef) (err error) {

	err = os.Mkdir(sandboxDef.SandboxDir, globals.PublicDirectoryAttr)
	if err != nil {
		return err
	}

	dataDir := path.Join(sandboxDef.SandboxDir, globals.DataDirName)
	err = os.Mkdir(dataDir, globals.PublicDirectoryAttr)
	if err != nil {
		return err
	}

	err = renderSandboxConfigTemplate(sandboxDef)

	return nil
}

func CreateStandaloneSandbox(sandboxDef SandboxDef) (err error) {
	return createStandaloneSandbox(sandboxDef)
}
