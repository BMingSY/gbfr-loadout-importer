package main

import (
	"strconv"
	"testing"
)

func TestResolveWebsiteMasteryUsesSaveHashes(t *testing.T) {
	mapping, err := loadMasterTraitMap()
	if err != nil {
		t.Fatal(err)
	}
	byID := mapping["pl1200"]
	if len(byID) != 90 {
		t.Fatalf("Charlotta mapping has %d selectable nodes, want 90", len(byID))
	}

	player := buildRemotePlayer{Character: buildRemoteCharacter{Type: "Pl1200"}}
	count := 0
	for id := range byID {
		if count == 50 {
			break
		}
		value, parseErr := strconv.ParseUint(id, 16, 32)
		if parseErr != nil {
			t.Fatal(parseErr)
		}
		player.MasterTraits = append(player.MasterTraits, buildRemoteMasterTrait{ID: uint32(value), On: true})
		count++
	}
	// This is one of the website's derived branch-root IDs. It must not be
	// copied into the save's 3007 vector.
	player.MasterTraits = append(player.MasterTraits, buildRemoteMasterTrait{ID: 0x1B4C9BAC, On: true})

	hashes, ignored, err := resolveWebsiteMastery(player)
	if err != nil {
		t.Fatal(err)
	}
	if len(hashes) != 50 {
		t.Fatalf("resolved %d hashes, want 50", len(hashes))
	}
	if ignored != 1 {
		t.Fatalf("ignored %d derived nodes, want 1", ignored)
	}
}
