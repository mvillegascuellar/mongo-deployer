package sandbox

import (
	"fmt"
	"os"
	"path"
	"text/template"

	"github.com/mvillegascuellar/mongo-deployer/globals"
)

type SandboxConfig struct {
	Basedir string
	Datadir string
	Port    string
}

func renderSandboxConfigTemplate(sb SandboxDef) error {
	tmpl, err := template.ParseFiles("sandbox/templates/standalone/mongod.conf.tmpl")
	var sbconf SandboxConfig

	sbconf.Basedir = sb.SandboxDir
	sbconf.Datadir = path.Join(sb.SandboxDir, globals.DataDirName)
	sbconf.Port = sb.DbPort

	sbConfigFile := path.Join(sb.SandboxDir, "mongod.conf")
	fmt.Println(sbConfigFile)
	out, err := os.Create(sbConfigFile)
	if err != nil {
		return fmt.Errorf("Error creating config file: %s", err)
	}
	defer out.Close()

	return tmpl.Execute(out, sbconf)
}
