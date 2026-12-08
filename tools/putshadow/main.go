// Command putshadow reports a protective Put preview from a local JSON snapshot.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"quantmesh/config"
	"quantmesh/option/shadow"
)

const (
	formatJSON     = "json"
	formatMarkdown = "markdown"
	stdinPath      = "-"
	maxSamples     = 60
	minInterval    = 15 * time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "putshadow:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("putshadow", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("input", "", zhInputHelp)
	format := flags.String("format", formatJSON, zhFormatHelp)
	liveMarket := flags.Bool("deribit-market", false, zhDeribitHelp)
	testnet := flags.Bool("deribit-testnet", false, "使用 Deribit 测试网只读接口，须指定测试网保护组")
	accounts := flags.String("accounts", "", zhAccountsHelp)
	groupConfig := flags.String("group-config", "", zhGroupConfigHelp)
	groupID := flags.String("group-id", "", zhGroupIDHelp)
	deribitAccount := flags.Int64("deribit-account-id", 0, zhDeribitAccountHelp)
	gridOrigin := flags.String("quantmesh-origin", "", zhGridOriginHelp)
	samples := flags.Int("samples", 1, zhSamplesHelp)
	interval := flags.Duration("interval", minInterval, zhIntervalHelp)
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if *path == "" || flags.NArg() != 0 {
		return errors.New(zhInputRequired)
	}
	if *format != formatJSON && *format != formatMarkdown {
		return errors.New(zhInvalidFormat)
	}
	if *samples < 1 || *samples > maxSamples || *interval < minInterval ||
		(!*liveMarket && (*accounts != "" || *samples > 1 || *deribitAccount != 0 || *gridOrigin != "")) ||
		(*samples > 1 && *path == stdinPath) || *accounts == stdinPath || *deribitAccount < 0 {
		return errors.New(zhInvalidObservation)
	}
	group, err := readGroupConfig(*groupConfig, *groupID)
	if err != nil {
		return err
	}
	if *testnet && (!*liveMarket || group == nil || group.OptionAccount.Environment != "testnet") {
		return errors.New("-deribit-testnet requires market collection and a testnet protection group")
	}
	collection := shadow.AccountCollection{Testnet: *testnet}
	if *deribitAccount > 0 {
		clientIDEnv, secretEnv := "PUTSHADOW_DERIBIT_READ_CLIENT_ID", "PUTSHADOW_DERIBIT_READ_CLIENT_SECRET"
		if *testnet {
			clientIDEnv, secretEnv = "PUTSHADOW_DERIBIT_TESTNET_READ_CLIENT_ID", "PUTSHADOW_DERIBIT_TESTNET_READ_CLIENT_SECRET"
		}
		collection.Deribit = &shadow.DeribitReadCredentials{ExpectedAccountID: *deribitAccount,
			ClientID: os.Getenv(clientIDEnv), ClientSecret: os.Getenv(secretEnv)}
	}
	if *gridOrigin != "" {
		collection.Grid = &shadow.GridReadAccess{Origin: *gridOrigin, SessionID: os.Getenv("PUTSHADOW_QUANTMESH_SESSION_ID")}
	}
	encoder := json.NewEncoder(stdout)
	if *samples == 1 {
		encoder.SetIndent("", "  ")
	}
	for sample := 0; sample < *samples; sample++ {
		if sample != 0 {
			timer := time.NewTimer(*interval)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		report, err := observeSample(ctx, *path, *accounts, *liveMarket, stdin, collection, group)
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if *format == formatMarkdown {
			if sample != 0 {
				if _, err := io.WriteString(stdout, "\n---\n\n"); err != nil {
					return err
				}
			}
			if err := writeMarkdown(stdout, report); err != nil {
				return err
			}
		} else if err := encoder.Encode(report); err != nil {
			return err
		}
	}
	return nil
}

func readGroupConfig(path, id string) (*config.OptionProtectionGroup, error) {
	if path == "" && id == "" {
		return nil, nil
	}
	if path == "" || id == "" || path == stdinPath {
		return nil, errors.New(zhGroupFlagsRequired)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open protection group export: %w", err)
	}
	defer file.Close()
	group, err := config.ReadOptionProtectionExport(file, id)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func observeSample(ctx context.Context, path, accountPath string, liveMarket bool, stdin io.Reader, collection shadow.AccountCollection, group *config.OptionProtectionGroup) (shadow.Report, error) {
	input := stdin
	if path != stdinPath {
		file, err := os.Open(path)
		if err != nil {
			return shadow.Report{}, fmt.Errorf(zhOpenSnapshot, err)
		}
		defer file.Close()
		input = file
	}
	if !liveMarket {
		if group != nil {
			return shadow.PreviewConfigured(input, *group)
		}
		return shadow.Preview(input)
	}
	var accounts io.Reader
	if accountPath != "" {
		file, err := os.Open(accountPath)
		if err != nil {
			return shadow.Report{}, fmt.Errorf(zhOpenSnapshot, err)
		}
		defer file.Close()
		accounts = file
	}
	if group != nil {
		return shadow.PreviewConfiguredWithAccounts(ctx, input, accounts, collection, *group)
	}
	return shadow.PreviewWithAccounts(ctx, input, accounts, collection)
}
