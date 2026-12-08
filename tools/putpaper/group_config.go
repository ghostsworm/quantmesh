package main

import (
	"context"
	"fmt"
	"os"

	"quantmesh/config"
	"quantmesh/option/paper"
)

func openScenarioLedger(ctx context.Context, path, configPath string, plan scenario, portfolio bool) (*paper.Ledger, error) {
	if configPath == "" && portfolio {
		return nil, fmt.Errorf("-portfolio requires -group-config")
	}
	if configPath == "" {
		return paper.Open(ctx, path, plan.GroupID, plan.Seed)
	}
	file, err := os.Open(configPath)
	if err != nil {
		return nil, fmt.Errorf("open exported paper group configuration: %w", err)
	}
	defer file.Close()
	group, err := config.ReadOptionProtectionExport(file, plan.GroupID)
	if err != nil {
		return nil, err
	}
	if portfolio {
		return paper.OpenPortfolio(ctx, path, plan.GroupID, plan.Seed, group)
	}
	return paper.OpenConfigured(ctx, path, plan.GroupID, plan.Seed, group)
}
