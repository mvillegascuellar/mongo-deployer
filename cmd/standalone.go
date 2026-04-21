/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path"

	"github.com/mvillegascuellar/mongo-deployer/common"
	"github.com/mvillegascuellar/mongo-deployer/globals"
	"github.com/mvillegascuellar/mongo-deployer/sandbox"
	"github.com/spf13/cobra"
)

func fillSandboxDefinition(cmd *cobra.Command, args []string) (sandbox.SandboxDef, error) {
	var sd sandbox.SandboxDef
	var binarySandboxDir string

	sd.DbVersion = args[0]
	binarySandboxDir, _ = cmd.Flags().GetString(globals.SandboxBinaryLabel)

	binarySandboxDir = path.Join(binarySandboxDir, sd.DbVersion)
	sd.SandboxBaseDir, _ = cmd.Flags().GetString(globals.SandboxHomeLabel)
	sd.SandboxBinaryDir = binarySandboxDir
	sandboxName := globals.SandboxStandalonePrefix + "_" + sd.DbVersion
	sd.SandboxDir = path.Join(sd.SandboxBaseDir, sandboxName)
	sd.DbPort = "27017"

	if !common.DirExists(binarySandboxDir) {
		fmt.Printf("directory %s does not exist\n", binarySandboxDir)
		os.Exit(1)
	}

	return sd, nil
}

func singleSandbox(cmd *cobra.Command, args []string) {
	var sd sandbox.SandboxDef
	common.CheckOrigin(args)
	sd, _ = fillSandboxDefinition(cmd, args)
	sandbox.CreateStandaloneSandbox(sd)
}

// standaloneCmd represents the standalone command
var standaloneCmd = &cobra.Command{
	Use:   "standalone",
	Short: "deploy a single sandbox",
	Long:  `Creates and deploy a single sandbox`,
	Run:   singleSandbox,
}

func init() {
	deployCmd.AddCommand(standaloneCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// standaloneCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// standaloneCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
