package savecodec

// Character IDs vary between converted and DLC saves. Resolve names from the
// hash stored in each loadout slot instead of guessing by character position.
var characterNameByHash = map[uint32]string{
	0x2A26B1B2: "古兰", 0xA4ACBA76: "姬塔", 0x18E2F9F9: "卡塔莉娜", 0x079DF0CC: "拉卡姆",
	0x4D0A60C3: "伊欧", 0xDD7A151E: "欧根", 0xC8616284: "萝赛塔", 0x978E4B18: "冈达葛萨",
	0xC3FFD418: "菲莉", 0x22E437E5: "兰斯洛特", 0x2EBE91D5: "巴恩", 0xBDEF7181: "珀西瓦尔",
	0x627BCB0D: "齐格飞", 0xFD3BE362: "夏洛特", 0xBAD16E3B: "索恩", 0xFC6CDF7B: "尤达拉哈",
	0xE7053919: "娜露梅", 0x1BB37EF0: "伽兰查", 0x0D21B430: "塞达", 0xA3A3CB2F: "伊德",
	0xF0EB77EF: "巴萨拉卡", 0xAA66178A: "卡莉奥丝特罗", 0x718E1A14: "圣德芬", 0x296471BE: "希耶提",
	0x74DD4C79: "菲迪埃尔", 0x9A8AF295: "贝阿朵丽丝", 0x25D46F4B: "玛琪拉菲菈", 0x9B15CFB1: "尤斯提斯",
	0x646C3168: "芙劳",
}
