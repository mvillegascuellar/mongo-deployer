/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"os"

	"github.com/mvillegascuellar/mongo-deployer/defaults"
	"github.com/mvillegascuellar/mongo-deployer/globals"
	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "mongo-deployer",
	Short: "Deploy MongoDB Topologies fast and easy",
	Long:  `Deploy MongoDB Topologies fast and easy`,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	// rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.mongo-deployer.yaml)")
	rootCmd.PersistentFlags().StringP(globals.SandboxHomeLabel, "", defaults.SandboxHome, "Sandbox home folder")
	rootCmd.PersistentFlags().StringP(globals.SandboxBinaryLabel, "", defaults.SandboxBinary, "Binary repository")

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	//rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
