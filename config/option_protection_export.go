package config

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"

	"gopkg.in/yaml.v3"
)

const maxGroupConfigBytes = 512 << 10

var groupInteger = regexp.MustCompile(`^-?(0|[1-9][0-9]{0,18})$`)

// ReadOptionProtectionExport reads only an exported group list. It does not
// load a host configuration, verify account ownership or access credentials.
func ReadOptionProtectionExport(source io.Reader, id string) (OptionProtectionGroup, error) {
	var missing OptionProtectionGroup
	data, err := io.ReadAll(io.LimitReader(source, maxGroupConfigBytes+1))
	if err != nil {
		return missing, fmt.Errorf("read protection group export: %w", err)
	}
	if len(data) > maxGroupConfigBytes {
		return missing, errors.New("protection group export exceeds size limit")
	}
	var tree yaml.Node
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&tree); err != nil || !plainGroupConfigNode(&tree) {
		return missing, errors.New("expected a protection-group-only JSON or YAML document with exact integers")
	}
	if err := decoder.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return missing, errors.New("expected exactly one protection export document")
	}
	var generic map[string]any
	if err := tree.Decode(&generic); err != nil || len(generic) != 1 {
		return missing, errors.New("invalid protection export; provide only option_protection_groups")
	}
	raw, ok := generic["option_protection_groups"]
	if !ok {
		return missing, errors.New("protection export requires option_protection_groups")
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		return missing, fmt.Errorf("encode protection export: %w", err)
	}
	var groups []OptionProtectionGroup
	if err := json.Unmarshal(encoded, &groups); err != nil || len(groups) == 0 {
		return missing, errors.New("invalid or empty protection group list")
	}
	if err := ValidateOptionProtectionPolicies(groups); err != nil {
		return missing, err
	}
	for _, group := range groups {
		if group.ID == id {
			return group, nil
		}
	}
	return missing, errors.New("selected group not found in the protection export")
}

func plainGroupConfigNode(n *yaml.Node) bool {
	stack := []*yaml.Node{n}
	for len(stack) != 0 {
		last := len(stack) - 1
		current := stack[last]
		stack = stack[:last]
		if current.Anchor != "" || current.Kind == yaml.AliasNode || current.Tag == "!!merge" {
			return false
		}
		if current.Kind == yaml.ScalarNode && current.Tag != "!!str" && (current.Tag != "!!int" || !groupInteger.MatchString(current.Value)) {
			return false
		}
		stack = append(stack, current.Content...)
	}
	return true
}

// OptionProtectionFingerprint identifies an effective policy independent of
// export format and membership order. It does not authenticate the document.
func OptionProtectionFingerprint(group OptionProtectionGroup) (string, error) {
	group.BotIDs = slices.Clone(group.BotIDs)
	slices.Sort(group.BotIDs)
	data, err := json.Marshal(group)
	if err != nil {
		return "", fmt.Errorf("encode protection policy: %w", err)
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}
