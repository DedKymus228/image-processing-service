package cmd

import (
	"image-processing-service/server"

	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Command to start the server",
	Long: `Launch the web server for the URL shortening service.
Connects to PostgreSQL and listens for incoming requests on the specified port.`,
	Run: func(cmd *cobra.Command, args []string) {
		port := cmd.Flag("port").Value.String()
		origin := cmd.Flag("origin").Value.String()

		server.StartServer(port, origin)
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.Flags().StringP("port", "p", "8080", "Port to listen on")
	serverCmd.Flags().StringP("origin", "o", "http://localhost", "Origin to listen on")
}
