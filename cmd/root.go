package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "cloudctl",
	Short: "A unified CLI for managing multi-cloud resources",
	Long: `CloudCtl is a unified command-line interface for managing resources 
across AWS, Google Cloud Platform, and Microsoft Azure.

Examples:
  cloudctl list instances --provider aws
  cloudctl create instance --provider gcp --name my-vm
  cloudctl delete bucket --provider azure --name my-bucket`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "configs", "", "configs file (default is $HOME/.cloudctl.yaml)")
	rootCmd.PersistentFlags().StringP("provider", "p", "", "Cloud provider (aws, gcp, azure)")
	rootCmd.PersistentFlags().StringP("output", "o", "table", "Output format (table, json, yaml)")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)
		viper.AddConfigPath(home)
		viper.SetConfigType("yaml")
		viper.SetConfigName(".cloudctl")
	}

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using configs file:", viper.ConfigFileUsed())
	}
}
