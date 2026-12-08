// Command putpaper drives a durable, offline opening-admission simulation.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"

	"quantmesh/option/paper"
)

const (
	inputVersion      = 1
	maxScenarioBytes  = 2 << 20
	maxScenarioEvents = 2000
	stdinPath         = "-"
	zhDatabase        = "专用模拟库路径，须以 .putpaper.sqlite 结尾"
	zhInput           = "模拟脚本 JSON 路径；使用 - 从标准输入读取"
	zhGroupConfig     = "保护组列表 JSON/YAML 路径，仅接受 option_protection_groups 段"
)

type scenario struct {
	Version int           `json:"schema_version"`
	GroupID string        `json:"group_id"`
	Seed    *paper.Seed   `json:"seed"`
	Events  []paper.Event `json:"events"`
}

type report struct {
	Mode     string          `json:"mode"`
	Receipts []paper.Receipt `json:"receipts"`
	Snapshot paper.Snapshot  `json:"snapshot"`
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "putpaper:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) (resultErr error) {
	flags := flag.NewFlagSet("putpaper", flag.ContinueOnError)
	flags.SetOutput(stderr)
	path := flags.String("db", "", zhDatabase)
	input := flags.String("input", "", zhInput)
	groupConfig := flags.String("group-config", "", zhGroupConfig)
	portfolio := flags.Bool("portfolio", false, "启用独立的网格与 Put 组合模拟账本，要求 -group-config")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() != 0 || *path == "" || *input == "" {
		return errors.New("putpaper requires -db and -input")
	}
	var source io.Reader = stdin
	if *input != stdinPath {
		f, err := os.Open(*input)
		if err != nil {
			return fmt.Errorf("open paper scenario: %w", err)
		}
		defer f.Close()
		source = f
	}
	plan, err := decode(source)
	if err != nil {
		return err
	}
	ledger, err := openScenarioLedger(ctx, *path, *groupConfig, plan, *portfolio)
	if err != nil {
		return err
	}
	defer func() {
		if err := ledger.Close(); err != nil {
			resultErr = errors.Join(resultErr, err)
		}
	}()
	result := report{Mode: "paper", Receipts: make([]paper.Receipt, 0, len(plan.Events))}
	for i, e := range plan.Events {
		r, err := ledger.Apply(ctx, e)
		if err != nil {
			return fmt.Errorf("paper event %d failed (earlier events remain committed): %w", i+1, err)
		}
		result.Receipts = append(result.Receipts, r)
	}
	result.Snapshot, err = ledger.Snapshot(ctx)
	if err != nil {
		return err
	}
	e := json.NewEncoder(stdout)
	e.SetIndent("", "  ")
	return e.Encode(result)
}

func decode(source io.Reader) (scenario, error) {
	var plan scenario
	data, err := io.ReadAll(io.LimitReader(source, maxScenarioBytes+1))
	if err != nil {
		return plan, fmt.Errorf("read paper scenario: %w", err)
	}
	if len(data) > maxScenarioBytes {
		return plan, errors.New("paper scenario exceeds size limit")
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&plan); err != nil {
		return plan, fmt.Errorf("parse paper scenario: %w", err)
	}
	if err := d.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return plan, errors.New("expected exactly one paper scenario object")
	}
	if plan.Version != inputVersion || len(plan.Events) > maxScenarioEvents {
		return plan, errors.New("unsupported paper scenario version or event count")
	}
	return plan, nil
}
