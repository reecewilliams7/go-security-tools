package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func init() {
	createClientCredentialsCmd.Flags().IntP(CountFlag, "c", 1, "The count to create.")
	createClientCredentialsCmd.Flags().StringP(ClientIdTypeFlag, "t", ClientIdTypeUUIDv7, "The type of Client ID to create. Options are 'uuidv7', 'short-uuid', and 'nanoid'.")
	createClientCredentialsCmd.Flags().StringP(ClientSecretTypeFlag, "s", ClientSecretTypeCryptoRand, "The type of Client Secret to create. Options are 'crypto-rand'.")
	createClientCredentialsCmd.Flags().IntP(SecretLengthFlag, "l", 32, "Number of random bytes to use for the client secret (16–64).")
	createClientCredentialsCmd.Flags().StringP(SecretEncodingFlag, "e", SecretEncodingBase64, "Encoding for the client secret. Options are 'base64', 'base64url', and 'hex'.")
	clientCredentialsCmd.AddCommand(createClientCredentialsCmd)
}

var createClientCredentialsCmd = &cobra.Command{
	Use:   "create",
	Short: "Creates a Client ID and Secret that can be used as Client Credentials in OAuth2.0 and OpenID Connect",
	Long:  "Creates a Client ID and Secret pair for use with OAuth2.0 and OpenID Connect flows.",
	PreRunE: func(cmd *cobra.Command, _ []string) error {
		if err := viper.BindPFlag(CountFlag, cmd.Flags().Lookup(CountFlag)); err != nil {
			return err
		}
		if err := viper.BindPFlag(ClientIdTypeFlag, cmd.Flags().Lookup(ClientIdTypeFlag)); err != nil {
			return err
		}
		if err := viper.BindPFlag(ClientSecretTypeFlag, cmd.Flags().Lookup(ClientSecretTypeFlag)); err != nil {
			return err
		}
		if err := viper.BindPFlag(SecretLengthFlag, cmd.Flags().Lookup(SecretLengthFlag)); err != nil {
			return err
		}
		if err := viper.BindPFlag(SecretEncodingFlag, cmd.Flags().Lookup(SecretEncodingFlag)); err != nil {
			return err
		}
		return nil
	},
	RunE: func(_ *cobra.Command, _ []string) error {
		count := viper.GetInt(CountFlag)
		clientIDType := viper.GetString(ClientIdTypeFlag)
		clientSecretType := viper.GetString(ClientSecretTypeFlag)
		secretLength := viper.GetInt(SecretLengthFlag)
		secretEncoding := viper.GetString(SecretEncodingFlag)

		ccc, err := buildClientCredentialsCreator(clientIDType, clientSecretType, secretLength, secretEncoding)
		if err != nil {
			return err
		}

		for range count {
			fmt.Println("**********************************************************")

			cc, err := ccc.CreateClientCredentials()
			if err != nil {
				return fmt.Errorf("creating client credentials: %w", err)
			}

			fmt.Println("Client ID:")
			fmt.Printf("%s\n", cc.ClientID())
			fmt.Println("Client Secret:")
			fmt.Printf("%s\n", cc.ClientSecret())
			fmt.Println("**********************************************************")
		}

		return nil
	},
}
