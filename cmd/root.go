package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/amila-ku/webup/aws"
	"github.com/spf13/cobra"

	homedir "github.com/mitchellh/go-homedir"
	"github.com/spf13/viper"
)

var cfgFile string

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "webup",
	Short: "An easier way to setup static website hosting",
	Long: `Webup is a CLI to perform full configuration of static website hosting. 
Which includes setting up DNS entries, uploading 
static files and creating other resources required.`,
	// errors are reported once by Execute; don't dump usage for runtime failures
	SilenceUsage:  true,
	SilenceErrors: true,
	// Uncomment the following line if your bare application
	// has an action associated with it:
	// Run: func(cmd *cobra.Command, args []string) { },
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	cobra.CheckErr(rootCmd.ExecuteContext(context.Background()))
}

func init() {
	cobra.OnInitialize(initConfig)

	// Here you will define your flags and configuration settings.
	// Cobra supports persistent flags, which, if defined here,
	// will be global for your application.

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.webup.yaml)")
	rootCmd.PersistentFlags().String("region", "", "AWS region for the website bucket (default: region from AWS config/env, else "+aws.DefaultRegion+")")
	cobra.CheckErr(viper.BindPFlag("region", rootCmd.PersistentFlags().Lookup("region")))

	// Cobra also supports local flags, which will only run
	// when this action is called directly.
	rootCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}

// region returns the region from --region or the "region" key of the config file.
// Empty means: let the AWS SDK decide.
func region() string {
	return viper.GetString("region")
}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		// Find home directory.
		home, err := homedir.Dir()
		cobra.CheckErr(err)

		// Search config in home directory with name ".webup" (without extension).
		viper.AddConfigPath(home)
		viper.SetConfigName(".webup")
	}

	viper.AutomaticEnv() // read in environment variables that match

	// If a config file is found, read it in.
	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintln(os.Stderr, "Using config file:", viper.ConfigFileUsed())
	}
}
