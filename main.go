package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ignite/cli/v29/ignite/pkg/cosmosaccount"
	"github.com/ignite/cli/v29/ignite/pkg/cosmosclient"

	sdk "github.com/cosmos/cosmos-sdk/types"
	querytypes "github.com/cosmos/cosmos-sdk/types/query"

	sastypes "openshort/x/sas/types"
)

const (
	defaultNodeAddress = "http://127.0.0.1:26657"
	defaultHome        = "/Users/guyuxiang/.openshort"
	defaultPrefix      = "cosmos"
)

type appConfig struct {
	node           string
	home           string
	prefix         string
	keyringBackend string
	gas            string
	gasPrices      string
	fees           string
	generateOnly   bool
	from           string
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	cfg := &appConfig{}

	cmd := &cobra.Command{
		Use:   "openshortcli",
		Short: "Standalone Go client for the openshort chain",
	}

	cmd.PersistentFlags().StringVar(&cfg.node, "node", defaultNodeAddress, "CometBFT RPC address")
	cmd.PersistentFlags().StringVar(&cfg.home, "home", defaultHome, "chain home directory for keyring access")
	cmd.PersistentFlags().StringVar(&cfg.prefix, "prefix", defaultPrefix, "bech32 address prefix")
	cmd.PersistentFlags().StringVar(&cfg.keyringBackend, "keyring-backend", string(cosmosaccount.KeyringTest), "keyring backend: test|os|memory")
	cmd.PersistentFlags().StringVar(&cfg.gas, "gas", cosmosclient.GasAuto, "gas limit or 'auto'")
	cmd.PersistentFlags().StringVar(&cfg.gasPrices, "gas-prices", "", "gas prices, for example 0.01stake")
	cmd.PersistentFlags().StringVar(&cfg.fees, "fees", "", "fees, for example 10stake")
	cmd.PersistentFlags().BoolVar(&cfg.generateOnly, "generate-only", false, "generate the transaction but do not broadcast")

	cmd.AddCommand(newAccountCmd(cfg))
	cmd.AddCommand(newQueryCmd(cfg))
	cmd.AddCommand(newTxCmd(cfg))

	return cmd
}

func newAccountCmd(cfg *appConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "account",
		Short: "Account helpers",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "address [name-or-address]",
		Short: "Print the bech32 address for an account in the configured keyring",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := newClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			account, err := client.Account(args[0])
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), addr)
			return nil
		},
	})

	return cmd
}

func newQueryCmd(cfg *appConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "query",
		Short: "Query the openshort chain",
	}

	cmd.AddCommand(
		newQueryParamsCmd(cfg),
		newQueryResolveCmd(cfg),
		newQueryLinkCmd(cfg),
		newQueryLinksCmd(cfg),
		newQueryOwnerLinksCmd(cfg),
		newQueryStatsCmd(cfg),
		newQueryEscrowCmd(cfg),
		newQueryBlacklistCmd(cfg),
	)

	return cmd
}

func newTxCmd(cfg *appConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tx",
		Short: "Broadcast sas transactions through the standalone Go client",
	}

	cmd.PersistentFlags().StringVar(&cfg.from, "from", "", "key name or bech32 address used to sign transactions")

	cmd.AddCommand(
		newTxBuyShortURLCmd(cfg),
		newTxSetLongURLCmd(cfg),
		newTxSetSellCmd(cfg),
		newTxSetPriceCmd(cfg),
		newTxRenewCmd(cfg),
		newTxBuyShortURLEscrowCmd(cfg),
		newTxConfirmEscrowCmd(cfg),
		newTxCancelEscrowCmd(cfg),
		newTxBatchSetLongURLCmd(cfg),
		newTxAddBlacklistCmd(cfg),
	)

	return cmd
}

func newQueryParamsCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "params",
		Short: "Show sas module parameters",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			queryClient, err := newQueryClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			resp, err := queryClient.Params(cmd.Context(), &sastypes.QueryParamsRequest{})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp)
		},
	}
}

func newQueryResolveCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "resolve [short-url]",
		Short: "Resolve a short URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			queryClient, err := newQueryClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			resp, err := queryClient.Resolve(cmd.Context(), &sastypes.QueryResolveRequest{ShortUrl: args[0]})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp)
		},
	}
}

func newQueryLinkCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "link [short-url]",
		Short: "Show a short link",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			queryClient, err := newQueryClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			resp, err := queryClient.Link(cmd.Context(), &sastypes.QueryLinkRequest{ShortUrl: args[0]})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp)
		},
	}
}

func newQueryLinksCmd(cfg *appConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "links",
		Short: "List short URLs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			queryClient, err := newQueryClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			page, limit, err := readPaginationFlags(cmd)
			if err != nil {
				return err
			}

			resp, err := queryClient.Links(cmd.Context(), &sastypes.QueryLinksRequest{
				Pagination: newPageRequest(page, limit),
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp)
		},
	}

	addPaginationFlags(cmd)
	return cmd
}

func newQueryOwnerLinksCmd(cfg *appConfig) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "owner-links [owner]",
		Short: "List links owned by an address",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			queryClient, err := newQueryClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			page, limit, err := readPaginationFlags(cmd)
			if err != nil {
				return err
			}

			resp, err := queryClient.OwnerLinks(cmd.Context(), &sastypes.QueryOwnerLinksRequest{
				Owner:      args[0],
				Pagination: newPageRequest(page, limit),
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp)
		},
	}

	addPaginationFlags(cmd)
	return cmd
}

func newQueryStatsCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Show sas statistics",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			queryClient, err := newQueryClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			resp, err := queryClient.Stats(cmd.Context(), &sastypes.QueryStatsRequest{})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp)
		},
	}
}

func newQueryEscrowCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "escrow [short-url]",
		Short: "Show escrow state for a short URL",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			queryClient, err := newQueryClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			resp, err := queryClient.Escrow(cmd.Context(), &sastypes.QueryEscrowRequest{ShortUrl: args[0]})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp)
		},
	}
}

func newQueryBlacklistCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "blacklist",
		Short: "Show blacklist state",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			queryClient, err := newQueryClient(cmd.Context(), cfg)
			if err != nil {
				return err
			}
			resp, err := queryClient.Blacklist(cmd.Context(), &sastypes.QueryBlacklistRequest{})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp)
		},
	}
}

func newTxBuyShortURLCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "buy-short-url [short-url] [bid] [length]",
		Short: "Buy or auto-generate a short URL",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			bid, err := sdk.ParseCoinsNormalized(args[1])
			if err != nil {
				return err
			}

			length, err := parseUint32(args[2], "length")
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgBuyShortUrl{
				Buyer:    addr,
				ShortUrl: normalizeAutoShortURL(args[0]),
				Bid:      bid,
				Length:   length,
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxSetLongURLCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "set-long-url [short-url] [long-url]",
		Short: "Set the long URL for a short URL",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgSetLongUrl{
				Owner:    addr,
				ShortUrl: args[0],
				LongUrl:  args[1],
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxSetSellCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "set-sell [short-url] [is-sell]",
		Short: "Set sale status for a short URL",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			isSell, err := parseBool(args[1], "is-sell")
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgSetSell{
				Owner:    addr,
				ShortUrl: args[0],
				IsSell:   isSell,
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxSetPriceCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "set-price [short-url] [bid]",
		Short: "Set the sale price for a short URL",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			bid, err := sdk.ParseCoinsNormalized(args[1])
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgSetPrice{
				Owner:    addr,
				ShortUrl: args[0],
				Bid:      bid,
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxRenewCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "renew [short-url] [duration-seconds]",
		Short: "Renew a short URL lease",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			durationSeconds, err := parseUint64(args[1], "duration-seconds")
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgRenew{
				Owner:           addr,
				ShortUrl:        args[0],
				DurationSeconds: durationSeconds,
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxBuyShortURLEscrowCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "buy-short-url-escrow [short-url] [amount]",
		Short: "Start an escrow purchase for a short URL",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			amount, err := sdk.ParseCoinsNormalized(args[1])
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgBuyShortUrlEscrow{
				Buyer:    addr,
				ShortUrl: args[0],
				Amount:   amount,
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxConfirmEscrowCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "confirm-escrow [short-url]",
		Short: "Confirm an escrow purchase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgConfirmEscrow{
				Confirmor: addr,
				ShortUrl:  args[0],
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxCancelEscrowCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "cancel-escrow [short-url]",
		Short: "Cancel an escrow purchase",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgCancelEscrow{
				Canceler: addr,
				ShortUrl: args[0],
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxBatchSetLongURLCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "batch-set-long-url [short-url] [long-url-1,long-url-2,...]",
		Short: "Batch update long URLs for a short URL",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgBatchSetLongUrl{
				Owner:    addr,
				ShortUrl: args[0],
				LongUrls: splitCSV(args[1]),
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newTxAddBlacklistCmd(cfg *appConfig) *cobra.Command {
	return &cobra.Command{
		Use:   "add-blacklist [target] [is-domain]",
		Short: "Add a URL or domain to the blacklist",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, account, err := txClientAndAccount(cmd.Context(), cfg)
			if err != nil {
				return err
			}

			isDomain, err := parseBool(args[1], "is-domain")
			if err != nil {
				return err
			}

			addr, err := account.Address(cfg.prefix)
			if err != nil {
				return err
			}

			resp, err := client.BroadcastTx(cmd.Context(), account, &sastypes.MsgAddBlacklist{
				Admin:    addr,
				Target:   args[0],
				IsDomain: isDomain,
			})
			if err != nil {
				return err
			}
			return printJSON(cmd, resp.TxResponse)
		},
	}
}

func newClient(ctx context.Context, cfg *appConfig) (cosmosclient.Client, error) {
	options := []cosmosclient.Option{
		cosmosclient.WithNodeAddress(cfg.node),
		cosmosclient.WithHome(cfg.home),
		cosmosclient.WithBech32Prefix(cfg.prefix),
		cosmosclient.WithGas(cfg.gas),
		cosmosclient.WithGasPrices(cfg.gasPrices),
		cosmosclient.WithFees(cfg.fees),
		cosmosclient.WithGenerateOnly(cfg.generateOnly),
	}

	backend, err := parseKeyringBackend(cfg.keyringBackend)
	if err != nil {
		return cosmosclient.Client{}, err
	}
	options = append(options, cosmosclient.WithKeyringBackend(backend))

	return cosmosclient.New(ctx, options...)
}

func newQueryClient(ctx context.Context, cfg *appConfig) (sastypes.QueryClient, error) {
	client, err := newClient(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return sastypes.NewQueryClient(client.Context()), nil
}

func txClientAndAccount(ctx context.Context, cfg *appConfig) (cosmosclient.Client, cosmosaccount.Account, error) {
	if strings.TrimSpace(cfg.from) == "" {
		return cosmosclient.Client{}, cosmosaccount.Account{}, errors.New("--from is required for tx commands")
	}

	client, err := newClient(ctx, cfg)
	if err != nil {
		return cosmosclient.Client{}, cosmosaccount.Account{}, err
	}

	account, err := client.Account(cfg.from)
	if err != nil {
		return cosmosclient.Client{}, cosmosaccount.Account{}, err
	}

	return client, account, nil
}

func parseKeyringBackend(value string) (cosmosaccount.KeyringBackend, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", string(cosmosaccount.KeyringTest):
		return cosmosaccount.KeyringTest, nil
	case string(cosmosaccount.KeyringOS):
		return cosmosaccount.KeyringOS, nil
	case string(cosmosaccount.KeyringMemory):
		return cosmosaccount.KeyringMemory, nil
	default:
		return "", fmt.Errorf("unsupported keyring backend %q", value)
	}
}

func normalizeAutoShortURL(value string) string {
	if strings.EqualFold(value, "auto") {
		return ""
	}
	return value
}

func parseBool(value string, field string) (bool, error) {
	v, err := strconvParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s %q: %w", field, value, err)
	}
	return v, nil
}

func parseUint32(value string, field string) (uint32, error) {
	v, err := strconvParseUint(value, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", field, value, err)
	}
	return uint32(v), nil
}

func parseUint64(value string, field string) (uint64, error) {
	v, err := strconvParseUint(value, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", field, value, err)
	}
	return v, nil
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func addPaginationFlags(cmd *cobra.Command) {
	cmd.Flags().Uint64("page", 1, "pagination page")
	cmd.Flags().Uint64("limit", 100, "pagination limit")
}

func readPaginationFlags(cmd *cobra.Command) (uint64, uint64, error) {
	page, err := cmd.Flags().GetUint64("page")
	if err != nil {
		return 0, 0, err
	}
	limit, err := cmd.Flags().GetUint64("limit")
	if err != nil {
		return 0, 0, err
	}
	if page == 0 {
		return 0, 0, errors.New("page must be greater than 0")
	}
	if limit == 0 {
		return 0, 0, errors.New("limit must be greater than 0")
	}
	return page, limit, nil
}

func newPageRequest(page uint64, limit uint64) *querytypes.PageRequest {
	offset := uint64(0)
	if page > 1 {
		offset = (page - 1) * limit
	}
	return &querytypes.PageRequest{Offset: offset, Limit: limit, CountTotal: true}
}

func printJSON(cmd *cobra.Command, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), string(data))
	return nil
}

func strconvParseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "t", "true", "y", "yes":
		return true, nil
	case "0", "f", "false", "n", "no":
		return false, nil
	default:
		return false, fmt.Errorf("expected boolean")
	}
}

func strconvParseUint(value string, bits int) (uint64, error) {
	var out uint64
	for _, ch := range value {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("expected unsigned integer")
		}
		out = out*10 + uint64(ch-'0')
	}
	if value == "" {
		return 0, fmt.Errorf("expected unsigned integer")
	}
	if bits == 32 && out > uint64(^uint32(0)) {
		return 0, fmt.Errorf("value out of range")
	}
	return out, nil
}
