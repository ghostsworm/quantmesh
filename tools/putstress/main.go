// Command putstress compares synthetic or imported spot-grid stress scenarios.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"quantmesh/config"
	"quantmesh/option/paper"
)

const maxInputBytes = 1 << 20

type output struct {
	Stress    paper.StressReport  `json:"stress"`
	Preflight *paper.PutPreflight `json:"preflight,omitempty"`
	History   *historyInput       `json:"history,omitempty"`
}

type historyInput struct {
	SHA256     string `json:"sha256"`
	Source     string `json:"declared_source"`
	Instrument string `json:"instrument"`
	Quotes     int    `json:"quote_count"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "putstress:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("putstress", flag.ContinueOnError)
	fs.SetOutput(stderr)
	path := fs.String("input", "", "本地压力场景 JSON 文件")
	groupPath := fs.String("group-config", "", "可选的保护组导出配置，用于离线预检")
	groupID := fs.String("group-id", "", "用于离线预检的组 ID")
	historyPath := fs.String("history", "", "本地历史盘口及交割 JSON 文件")
	historyHash := fs.String("history-sha256", "", "历史数据清单中的 SHA-256")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if fs.NArg() != 0 || *path == "" || (*groupPath == "") != (*groupID == "") || (*historyPath == "") != (*historyHash == "") {
		return errors.New("provide -input and complete pairs of optional group or history arguments")
	}
	if *historyPath != "" && *groupPath != "" {
		return errors.New("offline preflight requires the standard synthetic comparison; run historical replay separately")
	}
	input, err := os.Open(*path)
	if err != nil {
		return fmt.Errorf("open stress input: %w", err)
	}
	defer input.Close()
	spec, err := decodeInput(input)
	if err != nil {
		return err
	}
	var result output
	if *historyPath != "" {
		history, digest, err := loadHistory(*historyPath, *historyHash)
		if err != nil {
			return err
		}
		result.Stress, err = paper.HistoricalStress(spec, history)
		if err != nil {
			return err
		}
		result.History = &historyInput{SHA256: digest, Source: history.Source, Instrument: history.Instrument, Quotes: len(history.Quotes)}
	} else {
		result.Stress, err = paper.StandardStress(spec)
		if err != nil {
			return err
		}
	}
	if *groupPath != "" {
		f, err := os.Open(*groupPath)
		if err != nil {
			return fmt.Errorf("open group export: %w", err)
		}
		defer f.Close()
		group, err := config.ReadOptionProtectionExport(f, *groupID)
		if err != nil {
			return err
		}
		preflight := paper.CheckPutReadiness(group, result.Stress)
		result.Preflight = &preflight
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}

func decodeInput(reader io.Reader) (paper.StressSpec, error) {
	var spec paper.StressSpec
	data, err := readInput(reader)
	if err != nil {
		return spec, err
	}
	if err := decodeObject(data, &spec); err != nil {
		return spec, err
	}
	return spec, nil
}

func loadHistory(path, expected string) (paper.StressHistory, string, error) {
	var history paper.StressHistory
	want, err := hex.DecodeString(expected)
	if err != nil || len(want) != sha256.Size {
		return history, "", errors.New("history SHA-256 must be a 64-digit hexadecimal digest")
	}
	file, err := os.Open(path)
	if err != nil {
		return history, "", fmt.Errorf("open historical input: %w", err)
	}
	defer file.Close()
	data, err := readInput(file)
	if err != nil {
		return history, "", err
	}
	got := sha256.Sum256(data)
	if !bytes.Equal(want, got[:]) {
		return history, "", errors.New("historical input does not match the expected SHA-256")
	}
	if err := decodeObject(data, &history); err != nil {
		return history, "", err
	}
	return history, hex.EncodeToString(got[:]), nil
}

func readInput(reader io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(reader, maxInputBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read stress input: %w", err)
	}
	if len(data) > maxInputBytes {
		return nil, errors.New("stress input exceeds size limit")
	}
	return data, nil
}

func decodeObject(data []byte, target any) error {
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(target); err != nil {
		return fmt.Errorf("decode stress input: %w", err)
	}
	if err := d.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return errors.New("expected one stress object")
	}
	return nil
}
