// Command puttestnet is an explicitly invoked, bounded private testnet probe.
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
	"path/filepath"
	"strings"
	"time"

	"quantmesh/config"
	"quantmesh/option/testnetprobe"
)

const (
	receiptSuffix    = ".puttestnet.json"
	receiptLimit     = 8192
	operationTimeout = time.Minute
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr, testnetprobe.Run); err != nil {
		fmt.Fprintln(os.Stderr, "puttestnet:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, probe func(context.Context, testnetprobe.Credentials, testnetprobe.Input) (testnetprobe.Result, error)) error {
	fs := flag.NewFlagSet("puttestnet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	group := fs.String("group-config", "", "测试网保护组导出文件")
	id := fs.String("group-id", "", "唯一的测试网 shadow 保护组 ID")
	action := fs.String("action", "", "显式指定 preflight、submit、inspect、cancel 或 settlement")
	receipt := fs.String("receipt", "", "持久化测试回执，路径须以 .puttestnet.json 结尾")
	instrument := fs.String("instrument", "", "submit 使用的 BTC 线性 USDC Put")
	quantity := fs.Int64("quantity-sat", 0, "submit BTC 聪数")
	limit := fs.Int64("limit-micros-per-btc", 0, "submit 限价，单位为 USDC 微单位/BTC")
	orderID := fs.String("order-id", "", "较旧回执核账时提供从交易所核对过的订单 ID")
	ioc := fs.Bool("ioc", false, "submit 限价 IOC，可部分成交；默认只挂单 GTC")
	confirm := fs.Bool("confirm-testnet-write", false, "明确允许本次测试网买入或撤单")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 || *group == "" || *id == "" {
		return errors.New("require group export and group ID")
	}
	if *action == testnetprobe.Preflight {
		if *receipt != "" || *orderID != "" {
			return errors.New("preflight does not accept a receipt or order ID")
		}
	} else if !strings.HasSuffix(*receipt, receiptSuffix) {
		return errors.New("require a .puttestnet.json receipt")
	}
	switch *action {
	case testnetprobe.Submit, testnetprobe.Cancel:
		if !*confirm {
			return errors.New("testnet mutation requires explicit -confirm-testnet-write")
		}
	case testnetprobe.Preflight, testnetprobe.Inspect, testnetprobe.Settlement:
		if *confirm {
			return errors.New("read-only action does not accept a write confirmation")
		}
	default:
		return errors.New("an explicit supported action is required")
	}
	file, err := os.Open(*group)
	if err != nil {
		return fmt.Errorf("open protection export: %w", err)
	}
	defer file.Close()
	g, err := config.ReadOptionProtectionExport(file, *id)
	if err != nil {
		return err
	}
	if g.OptionAccount.Environment != "testnet" || g.Mode != config.OptionProtectionShadow || len(g.BotIDs) != 1 {
		return errors.New("requires one Bot in a testnet shadow group")
	}
	in := testnetprobe.Input{Action: *action, Group: g, Instrument: *instrument, OrderID: *orderID, QuantitySat: *quantity, LimitMicros: *limit, IOC: *ioc}
	if *action == testnetprobe.Submit {
		if _, err := os.Lstat(*receipt); err == nil || !errors.Is(err, os.ErrNotExist) {
			return errors.New("submit requires a new, unused receipt; use inspect for retries")
		}
		in.StorePlan = func(p testnetprobe.Plan) error { return writeReceipt(*receipt, p) }
	} else if *action != testnetprobe.Preflight {
		p, err := readReceipt(*receipt)
		if err != nil {
			return err
		}
		in.Plan = &p
	}
	opctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	result, probeErr := probe(opctx, testnetprobe.Credentials{ClientID: os.Getenv("PUTTESTNET_CLIENT_ID"), Secret: os.Getenv("PUTTESTNET_CLIENT_SECRET")}, in)
	e := json.NewEncoder(stdout)
	e.SetIndent("", "  ")
	if err := e.Encode(result); err != nil {
		return errors.Join(probeErr, err)
	}
	return probeErr
}

func writeReceipt(path string, plan testnetprobe.Plan) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(f).Encode(plan); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func readReceipt(path string) (testnetprobe.Plan, error) {
	var plan testnetprobe.Plan
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > receiptLimit {
		return plan, errors.New("testnet receipt must be a small regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return plan, err
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, receiptLimit+1))
	d.DisallowUnknownFields()
	if err := d.Decode(&plan); err != nil {
		return plan, errors.New("testnet receipt has invalid fields")
	}
	if err := d.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return plan, errors.New("expected one testnet receipt")
	}
	return plan, nil
}
