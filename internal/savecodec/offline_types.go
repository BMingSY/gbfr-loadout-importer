package savecodec

import "context"

type runtimeWeaponTrait struct {
	Hash  uint32
	Level int
}
type runtimeCharacterGrowthSnapshot struct {
	Level        int
	BaseHP       int
	BaseATK      int
	BaseStun     float64
	BaseCritRate float64
	MasterHP     int
	MasterATK    int
	FateHP       int
	FateATK      int
	Permanent    LoadoutPermanentPanelStats
}

func loadoutRuntimeCharacterGrowth(uint32) (runtimeCharacterGrowthSnapshot, error) {
	return runtimeCharacterGrowthSnapshot{}, context.Canceled
}
func loadoutRuntimeWeaponObservation(uint32, uint32) (*LoadoutWeaponWrightstone, []runtimeWeaponTrait, error) {
	return nil, nil, context.Canceled
}
