// Command fwdctl is the change loop as single commands, for scripts and for
// checking a Forward instance by hand. It exists so nothing that uses it --
// a demo rig, a runbook -- ever reaches for curl against Forward: every
// subcommand is one forward-go-sdk call, printed.
//
// Credentials come from FWD_USER / FWD_PASS; the URL from --url or FWD_HOST.
package main

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/spf13/cobra"

	forward "github.com/forwardnetworks/forward-go-sdk/v26"
)

// globalFlags are the root persistent flags, resolved once in PersistentPreRunE and handed
// to every subcommand through the command's context -- so a subcommand never reads an
// environment variable or a flag pointer directly, and there is exactly one place that
// decides what "the Forward instance" and "the network" mean for this invocation.
type globalFlags struct {
	baseURL  string
	network  string
	insecure bool
	caBundle string
}

type ctxKey int

const clientKey ctxKey = iota

func client(cmd *cobra.Command) *forward.Client {
	return cmd.Context().Value(clientKey).(*forward.Client)
}

func network(cmd *cobra.Command) string {
	return cmd.Root().PersistentFlags().Lookup("network").Value.String()
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "fwdctl:", err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	flags := &globalFlags{}
	root := &cobra.Command{
		Use:   "fwdctl",
		Short: "Drive a Forward instance one SDK call at a time",
		Long: `Drive a Forward instance one SDK call at a time.

Credentials come from FWD_USER and FWD_PASS, the URL from --url or FWD_HOST, the network from --network or FWD_NETWORK.

What the SDK calls do that their names do not say is in the help topics: fwdctl help tls, writes, reads, permissions.`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// Help and the shell-completion generator need no Forward, so they must
			// not demand credentials.
			if cmd.Name() == "help" || cmd.Name() == "completion" || cmd.Name() == cobra.ShellCompRequestCmd || cmd.Name() == cobra.ShellCompNoDescRequestCmd ||
				cmd.Parent() != nil && cmd.Parent().Name() == "completion" {
				return nil
			}
			insecure := flags.insecure
			if insecure && flags.caBundle != "" {
				return fmt.Errorf("--insecure and --ca-bundle contradict each other: one turns verification off, the other trusts a CA")
			}
			if !cmd.Flags().Changed("insecure") && flags.caBundle == "" {
				insecure = isLoopbackURL(flags.baseURL)
			}
			var roots *x509.CertPool
			if flags.caBundle != "" {
				var err error
				if roots, err = forward.LoadRootCAs(flags.caBundle); err != nil {
					return err
				}
			}
			c, err := forward.NewClient(forward.Config{
				BaseURL: flags.baseURL, Username: os.Getenv("FWD_USER"), Password: os.Getenv("FWD_PASS"),
				NetworkID: flags.network, InsecureSkipVerify: insecure, RootCAs: roots, UserAgent: "fwdctl",
			})
			if err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 45*time.Minute)
			cmd.SetContext(context.WithValue(ctx, clientKey, c))
			// cancel is intentionally leaked to the process exit: cobra's Execute has no hook to
			// run it after RunE returns, and the timeout itself bounds the leak.
			_ = cancel
			return nil
		},
	}
	root.PersistentFlags().StringVar(&flags.baseURL, "url", envOr("FWD_HOST", "https://localhost:8443"),
		"Forward instance (env FWD_HOST)")
	root.PersistentFlags().StringVar(&flags.network, "network", os.Getenv("FWD_NETWORK"), "network id (env FWD_NETWORK)")
	root.PersistentFlags().BoolVar(&flags.insecure, "insecure", false, "skip TLS verification (default: only when --url is localhost, for a self-signed dev Forward)")

	root.PersistentFlags().StringVar(&flags.caBundle, "ca-bundle", os.Getenv("FWD_CA_BUNDLE"),
		"PEM file of CAs to trust for the server certificate, instead of the system roots (env FWD_CA_BUNDLE); keeps verification on")

	addHelpTopics(root)
	root.AddCommand(
		newCollectorsCmd(), newCollectorCmd(), newDevicesCmd(), newLocationsCmd(), newCloudAccountsCmd(), newJumpServersCmd(),
		newSnapshotCmd(), newChangeSetCmd(),
		newCommitCmd(), newRunCmd(), newChecksCmd(), newPathsCmd(), newTraceCmd(),
	)
	return root
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func dump(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// isLoopbackURL reports whether raw points at this machine, the only place a self-signed certificate is expected.
func isLoopbackURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch u.Hostname() {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}
