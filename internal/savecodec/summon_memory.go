package savecodec

import (
	"encoding/json"
	"fmt"
)

type SummonOption struct {
	Hash      uint32    `json:"hash"`
	Name      string    `json:"name"`
	MaxLevel  int       `json:"maxLevel"`
	Cost      int       `json:"cost"`
	EquipCost int       `json:"equipCost"`
	Tier      string    `json:"tier"`
	Mode      string    `json:"mode"`
	TypeName  string    `json:"typeName"`
	IsPercent bool      `json:"isPercent"`
	Values    []float64 `json:"values"`
}

const (
	summonInvalidTypeHash         uint32 = 0x887AE0B0
	summonMainTraitSafetyMaxLevel uint32 = 15
	summonSubParamSafetyMaxLevel  uint32 = 9
)

type SummonOptions struct {
	Types     []SummonOption      `json:"types"`
	Traits    []SummonOption      `json:"traits"`
	SubParams []SummonOption      `json:"subParams"`
	Rules     []SummonNaturalRule `json:"rules"`
}
type summonTypeFile struct {
	Summons []struct {
		Hash        string `json:"hash"`
		DisplayName string `json:"displayName"`
		Cost        int    `json:"cost"`
		TypeName    string `json:"typeName"`
	} `json:"summons"`
}
type summonSkillFile struct {
	Skills []struct {
		Hash        string `json:"hash"`
		DisplayName string `json:"displayName"`
		MaxLevel    int    `json:"maxLevel"`
	} `json:"skills"`
}
type summonSubParamFile struct {
	SubParams []struct {
		Hash        string    `json:"hash"`
		DisplayName string    `json:"displayName"`
		MaxLevel    int       `json:"maxLevel"`
		IsPercent   bool      `json:"isPercent"`
		Values      []float64 `json:"values"`
	} `json:"subParams"`
}

func (a *App) SummonGetOptions() (SummonOptions, error) {
	var types summonTypeFile
	var skills summonSkillFile
	var subParams summonSubParamFile
	if err := json.Unmarshal(summonTypesJSON, &types); err != nil {
		return SummonOptions{}, fmt.Errorf("解析召唤石种类映射失败: %w", err)
	}
	if err := json.Unmarshal(summonSkillsJSON, &skills); err != nil {
		return SummonOptions{}, fmt.Errorf("解析召唤石因子映射失败: %w", err)
	}
	if err := json.Unmarshal(summonSubParamsJSON, &subParams); err != nil {
		return SummonOptions{}, fmt.Errorf("解析召唤石副参数映射失败: %w", err)
	}
	rules, err := loadSummonNaturalRules()
	if err != nil {
		return SummonOptions{}, err
	}
	rulesByHash, err := summonNaturalRuleByHash(rules)
	if err != nil {
		return SummonOptions{}, err
	}
	result := SummonOptions{Rules: rules}
	for _, item := range types.Summons {
		h, e := ParseHashHex(item.Hash)
		if e != nil {
			continue
		}
		rule, ok := rulesByHash[h]
		if !ok {
			return SummonOptions{}, fmt.Errorf("召唤石 0x%08X 缺少天然规则", h)
		}
		result.Types = append(result.Types, SummonOption{Hash: h, Name: item.DisplayName, Cost: item.Cost, EquipCost: rule.EquipCost, Tier: rule.Tier, Mode: rule.Mode, TypeName: item.TypeName})
	}
	for _, item := range skills.Skills {
		h, e := ParseHashHex(item.Hash)
		if e == nil {
			result.Traits = append(result.Traits, SummonOption{Hash: h, Name: item.DisplayName, MaxLevel: item.MaxLevel})
		}
	}
	for _, item := range subParams.SubParams {
		h, e := ParseHashHex(item.Hash)
		if e == nil {
			result.SubParams = append(result.SubParams, SummonOption{Hash: h, Name: item.DisplayName, MaxLevel: item.MaxLevel, IsPercent: item.IsPercent, Values: item.Values})
		}
	}
	return result, nil
}
