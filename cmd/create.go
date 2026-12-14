package cmd

import (
	"fmt"

	"github.com/amila-ku/webup/aws"
	"github.com/spf13/cobra"
)

var webSiteName, route53HostedZoneID string
var skipBucketCreation bool

// createCmd represents the create command
var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Creates a new website in AWS",
	Long:  `Creates a new website for the given dns name.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Fprintln(cmd.OutOrStdout(), "Starting to set up bucket")
		if err := aws.NewWebResources(cmd.Context(), webSiteName, route53HostedZoneID, region(), skipBucketCreation); err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), "Done setting up bucket")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(createCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// createCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// createCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")

	createCmd.Flags().StringVarP(&webSiteName, "domain-name", "n", "", "Web site name")
	createCmd.Flags().StringVarP(&route53HostedZoneID, "hozted-zone-id", "z", "", "Route53 hosted zone id to create dns entries")
	createCmd.Flags().BoolVarP(&skipBucketCreation, "skip-bucket-creation", "k", false, "create dns entries without trying to create s3 bucket")

}
