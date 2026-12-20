package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	savecodec "github.com/BMingSY/gbfr-loadout-importer/internal/savecodec"
)

// BuildURLImportService turns a relink.cleista.cc build URL into the same
// portable loadout draft used by the offline editor. The frontend only receives
// JSON so this service remains easy to consume from Wails and future clients.
type BuildURLImportService struct{ ctx context.Context }

func NewBuildURLImportService() *BuildURLImportService       { return &BuildURLImportService{} }
func (s *BuildURLImportService) startup(ctx context.Context) { s.ctx = ctx }
func (s *BuildURLImportService) CurrentVersion() string      { return appVersion }
func (s *BuildURLImportService) FindDefaultSavePath() string {
	local := strings.TrimSpace(os.Getenv("LOCALAPPDATA"))
	if local == "" {
		home, _ := os.UserHomeDir()
		local = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(local, "GBFR", "Saved", "SaveGames", "SaveData1.dat")
}
func (s *BuildURLImportService) CheckForUpdate() (string, error) {
	info, err := (&App{}).CheckUpdate()
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(info)
	return string(encoded), err
}
func (s *BuildURLImportService) InstallUpdate(assetURL string) error {
	return (&App{ctx: s.ctx}).ApplyUpdate(assetURL)
}

type buildRemoteTrait struct {
	ID    uint32 `json:"id"`
	Name  string `json:"name"`
	Level int    `json:"level"`
}
type buildRemoteSigil struct {
	ID     uint32             `json:"id"`
	Name   string             `json:"name"`
	Level  int                `json:"level"`
	Traits []buildRemoteTrait `json:"traits"`
}
type buildRemoteSummon struct {
	ID         uint32           `json:"id"`
	Name       string           `json:"name"`
	AuraTrait  buildRemoteTrait `json:"auraTrait"`
	EquipBonus buildRemoteTrait `json:"equipBonus"`
}
type buildRemoteWeapon struct {
	ID   uint32 `json:"id"`
	Name string `json:"name"`
}
type buildRemoteOverMastery struct {
	ID    uint32  `json:"id"`
	Name  string  `json:"name"`
	Rank  int     `json:"rank"`
	Value float64 `json:"value"`
}
type buildRemoteSkill struct {
	ID   uint32 `json:"id"`
	Slot int    `json:"slot"`
	Name string `json:"name"`
}
type buildRemoteCharacter struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Slug string `json:"slug"`
}
type buildRemoteMasterTrait struct {
	ID uint32 `json:"id"`
	On bool   `json:"on"`
}
type buildRemotePlayer struct {
	Character    buildRemoteCharacter     `json:"character"`
	StyleName    string                   `json:"styleName"`
	Weapon       buildRemoteWeapon        `json:"weapon"`
	Sigils       []buildRemoteSigil       `json:"sigils"`
	Summons      []buildRemoteSummon      `json:"summons"`
	OverMastery  []buildRemoteOverMastery `json:"overMastery"`
	Skills       []buildRemoteSkill       `json:"skillLoadout"`
	MasterTraits []buildRemoteMasterTrait `json:"masterTraits"`
}
type buildRemoteResponse struct {
	Player buildRemotePlayer `json:"player"`
}

var buildURLPattern = regexp.MustCompile(`/build/([^/]+)/([0-9]+)-([0-9]+)`)

func buildHash(value uint32) string { return fmt.Sprintf("%08X", value) }

// The website also sends branch roots and 100-MSP rank cards. The embedded
// map contains only selectable 50-MSP nodes that belong in the save's 3007
// vector.
//
//go:embed internal/savecodec/data/master_trait_map.json
var masterTraitMapJSON []byte

var (
	masterTraitMapOnce sync.Once
	masterTraitMap     map[string]map[string]string
	masterTraitMapErr  error
)

func loadMasterTraitMap() (map[string]map[string]string, error) {
	masterTraitMapOnce.Do(func() {
		var payload struct {
			Nodes map[string]map[string]string `json:"nodes"`
		}
		if err := json.Unmarshal(masterTraitMapJSON, &payload); err != nil {
			masterTraitMapErr = fmt.Errorf("专精映射表无效: %w", err)
			return
		}
		masterTraitMap = payload.Nodes
	})
	return masterTraitMap, masterTraitMapErr
}

func resolveWebsiteMastery(player buildRemotePlayer) ([]string, int, error) {
	if len(player.MasterTraits) == 0 {
		return []string{}, 0, nil
	}
	mapping, err := loadMasterTraitMap()
	if err != nil {
		return nil, 0, err
	}
	character := strings.ToLower(strings.TrimSpace(player.Character.Type))
	byID, ok := mapping[character]
	if !ok {
		return nil, 0, fmt.Errorf("角色 %s 没有可用的专精映射表", player.Character.Type)
	}
	hashes := make([]string, 0, 50)
	seen := make(map[string]struct{}, 50)
	ignored := 0
	for _, trait := range player.MasterTraits {
		if !trait.On {
			continue
		}
		mapped, exists := byID[fmt.Sprintf("%08x", trait.ID)]
		if !exists {
			ignored++
			continue
		}
		if _, exists := seen[mapped]; exists {
			return nil, 0, fmt.Errorf("网站专精映射产生重复节点 %s", mapped)
		}
		seen[mapped] = struct{}{}
		hashes = append(hashes, mapped)
	}
	if len(hashes) > 50 {
		return nil, 0, fmt.Errorf("网站专精节点超过存档上限 50 个")
	}
	return hashes, ignored, nil
}

func fetchRemoteBuildURL(raw string) (buildRemoteResponse, error) {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return buildRemoteResponse{}, err
	}
	match := buildURLPattern.FindStringSubmatch(parsed.Path)
	if len(match) != 4 {
		return buildRemoteResponse{}, fmt.Errorf("不是支持的配装链接")
	}
	lang := parsed.Query().Get("lang")
	if lang == "" {
		lang = "zh-CN"
	}
	endpoint := parsed.Scheme + "://" + parsed.Host + "/cgi-bin/api.py?action=build&id=" + match[2] + "&slot=" + match[3] + "&lang=" + url.QueryEscape(lang)
	request, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return buildRemoteResponse{}, err
	}
	request.Header.Set("User-Agent", "GBFR-Build-Importer/0.1.0")
	client := &http.Client{Timeout: 30 * time.Second}
	var response *http.Response
	for attempt := 1; attempt <= 3; attempt++ {
		response, err = client.Do(request)
		if err == nil && response.StatusCode == http.StatusOK {
			break
		}
		if response != nil {
			_ = response.Body.Close()
		}
		if attempt < 3 {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
	}
	if err != nil {
		return buildRemoteResponse{}, fmt.Errorf("无法访问配装网站: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return buildRemoteResponse{}, fmt.Errorf("网站返回 HTTP %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return buildRemoteResponse{}, err
	}
	var result buildRemoteResponse
	if err := json.Unmarshal(data, &result); err != nil {
		return buildRemoteResponse{}, fmt.Errorf("网站返回的数据无法解析: %w", err)
	}
	if strings.TrimSpace(result.Player.Character.Name) == "" {
		return buildRemoteResponse{}, fmt.Errorf("网站没有返回有效角色")
	}
	return result, nil
}

func buildShareFromRemote(player buildRemotePlayer, charaHash string) (savecodec.LoadoutShare, int, error) {
	masteryHashes, ignoredMastery, err := resolveWebsiteMastery(player)
	if err != nil {
		return savecodec.LoadoutShare{}, 0, err
	}
	share := savecodec.LoadoutShare{
		Format: "gbfr-loadout", Version: 4, CharaHash: charaHash, OwnerCode: strings.ToUpper(strings.TrimSpace(player.Character.Type)),
		CharaName: player.Character.Name, Name: player.StyleName,
		WeaponHash: buildHash(player.Weapon.ID), WeaponName: player.Weapon.Name,
		MasteryHashes: masteryHashes,
	}
	for index, sigil := range player.Sigils {
		slot := index
		var primary, secondary buildRemoteTrait
		if len(sigil.Traits) > 0 {
			primary = sigil.Traits[0]
		}
		if len(sigil.Traits) > 1 {
			secondary = sigil.Traits[1]
		}
		share.Sigils = append(share.Sigils, savecodec.LoadoutShareSigil{
			Index: &slot, Hash: buildHash(sigil.ID), Name: sigil.Name, Level: sigil.Level,
			PrimaryTraitHash: buildHash(primary.ID), PrimaryTraitName: primary.Name, PrimaryTraitLevel: primary.Level,
			SecondaryTraitHash: buildHash(secondary.ID), SecondaryTraitName: secondary.Name, SecondaryTraitLevel: secondary.Level,
		})
	}
	for _, summon := range player.Summons {
		share.Summons = append(share.Summons, savecodec.LoadoutShareSummon{
			TypeHash: buildHash(summon.ID), Name: summon.Name,
			MainTraitHash: buildHash(summon.AuraTrait.ID), MainTraitName: summon.AuraTrait.Name, MainTraitLevel: summon.AuraTrait.Level,
			SubParamHash: buildHash(summon.EquipBonus.ID), SubParamName: summon.EquipBonus.Name, SubParamLevel: summon.EquipBonus.Level,
			Rank: 0,
		})
	}
	for _, skill := range player.Skills {
		share.Skills = append(share.Skills, savecodec.LoadoutSkill{Hash: buildHash(skill.ID), Name: skill.Name})
	}
	for index, overMastery := range player.OverMastery {
		share.OverLimit = append(share.OverLimit, savecodec.LoadoutShareOverLimit{Index: index, AttributeHash: buildHash(overMastery.ID), Name: overMastery.Name, Level: overMastery.Rank, Value: overMastery.Value})
	}
	for len(share.OverLimit) < 4 {
		share.OverLimit = append(share.OverLimit, savecodec.LoadoutShareOverLimit{Index: len(share.OverLimit)})
	}
	return share, ignoredMastery, nil
}

func buildFindCharacter(groups []savecodec.CharacterLoadouts, player buildRemotePlayer) *savecodec.CharacterLoadouts {
	for index := range groups {
		if groups[index].CharaName == player.Character.Name || strings.EqualFold(groups[index].CharaHash, player.Character.Type) {
			return &groups[index]
		}
	}
	return nil
}

type buildPreviewPayload struct {
	Character      *savecodec.CharacterLoadouts  `json:"character"`
	Groups         []savecodec.CharacterLoadouts `json:"groups"`
	Context        *savecodec.LoadoutEditContext `json:"context"`
	Share          savecodec.LoadoutShare        `json:"share"`
	ShareJSON      string                        `json:"shareJson"`
	Draft          *savecodec.LoadoutImportDraft `json:"draft"`
	MasteryWarning string                        `json:"masteryWarning,omitempty"`
}

// ConvertBuildURL fetches a website build and returns a portable gbfr-loadout
// JSON payload without opening a save. The JSON carries ownerCode so a separate
// editor can validate the character after the user chooses the target slot.
func (s *BuildURLImportService) ConvertBuildURL(rawURL string) (string, error) {
	remote, err := fetchRemoteBuildURL(rawURL)
	if err != nil {
		return "", err
	}
	share, ignoredMastery, err := buildShareFromRemote(remote.Player, "")
	if err != nil {
		return "", err
	}
	portable, err := json.Marshal(share)
	if err != nil {
		return "", err
	}
	result := struct {
		Character      buildRemoteCharacter   `json:"character"`
		Share          savecodec.LoadoutShare `json:"share"`
		ShareJSON      string                 `json:"shareJson"`
		MasterySynced  int                    `json:"masterySynced"`
		MasteryIgnored int                    `json:"masteryIgnored"`
	}{Character: remote.Player.Character, Share: share, ShareJSON: string(portable), MasterySynced: len(share.MasteryHashes), MasteryIgnored: ignoredMastery}
	encoded, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// PreviewBuildURL resolves a website build against a local save and returns a
// complete preview payload. It does not write the save.
func (s *BuildURLImportService) PreviewBuildURL(savePath, rawURL string) (string, error) {
	if strings.TrimSpace(savePath) == "" {
		return "", fmt.Errorf("存档路径不能为空")
	}
	remote, err := fetchRemoteBuildURL(rawURL)
	if err != nil {
		return "", err
	}
	app := savecodec.NewApp()
	groups, err := app.LoadoutList(savePath)
	if err != nil {
		return "", err
	}
	character := buildFindCharacter(groups, remote.Player)
	if character == nil {
		return "", fmt.Errorf("存档中没有角色 %s", remote.Player.Character.Name)
	}
	context, err := app.LoadoutEditContext(savePath, character.CharaHash)
	if err != nil {
		return "", err
	}
	share, ignoredMastery, err := buildShareFromRemote(remote.Player, character.CharaHash)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(share)
	if err != nil {
		return "", err
	}
	draft, err := app.LoadoutImportJSON(savePath, character.CharaHash, string(payload))
	if err != nil {
		return "", err
	}
	masteryWarning := ""
	if len(share.MasteryHashes) > 0 {
		masteryWarning = fmt.Sprintf("已同步 %d 个可选专精节点。网站的 %d 个根节点或 100 点专精卡由游戏自动计算，不直接写入存档。", len(share.MasteryHashes), ignoredMastery)
	}
	result := buildPreviewPayload{Character: character, Groups: groups, Context: context, Share: share, ShareJSON: string(payload), Draft: draft, MasteryWarning: masteryWarning}
	encoded, err := json.Marshal(result)
	if err != nil {
		return "", err
	}
	return string(encoded), nil
}

// ApplyBuildPreview writes a previously previewed build. outputPath empty means
// in-place write and lets the backend create its normal save backup.
func (s *BuildURLImportService) ApplyBuildPreview(savePath, previewJSON, outputPath string, targetUnitID uint32) (string, error) {
	var preview buildPreviewPayload
	if err := json.Unmarshal([]byte(previewJSON), &preview); err != nil {
		return "", fmt.Errorf("预览数据无效: %w", err)
	}
	if preview.Character == nil || preview.Draft == nil || preview.Context == nil {
		return "", fmt.Errorf("预览数据不完整")
	}
	if len(preview.Draft.Missing) > 0 {
		return "", fmt.Errorf("配装有无法解析的项目: %v", preview.Draft.Missing)
	}
	if targetUnitID == 0 {
		for _, slot := range preview.Context.Slots {
			if !slot.Occupied {
				targetUnitID = slot.UnitID
				break
			}
		}
	}
	if targetUnitID == 0 {
		return "", fmt.Errorf("没有空的配装槽，请选择目标槽位")
	}
	mastery := append([]string(nil), preview.Draft.MasteryHashes...)
	write := savecodec.LoadoutWrite{
		UnitID: targetUnitID, ExpectCharaHash: preview.Character.CharaHash, Op: "write", Name: preview.Share.Name,
		WeaponSlotID: preview.Draft.WeaponSlotID, SigilSlotIDs: preview.Draft.SigilSlotIDs, SkillHashes: preview.Draft.SkillHashes,
		WeaponSkillHashes: preview.Draft.WeaponSkillHashes, MasteryHashes: mastery,
		SummonSlotIDs: preview.Draft.SummonSlotIDs, ConstructedSigils: preview.Draft.ConstructedSigils,
	}
	result, err := savecodec.NewApp().LoadoutApplyWithResources(savePath, outputPath, savecodec.LoadoutApplyRequest{
		Changes: []savecodec.LoadoutWrite{write}, ImportPayload: preview.Draft.ApplyPayload,
	})
	if err != nil {
		return "", err
	}
	encoded, err := json.Marshal(result)
	return string(encoded), err
}
