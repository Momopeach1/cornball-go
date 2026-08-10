package models

import "math/rand/v2"

// MerchantItem is a single item in the merchant's stock with a price.
type MerchantItem struct {
	Name  string
	Price int
	Sold  bool
}

// itemPrices defines how much each item costs at the merchant.
var itemPrices = map[string]int{
	"Health Potion":       15,
	"Greater Health Potion": 30,
	"Potion of Strength":  25,
	"Potion of Fortitude": 25,
	"Scroll of Teleport":  20,
	"Scroll of Protection": 20,
	"Arrow Bundle":        10,
	"Barbed Arrows":       18,
	"Dagger":              12,
	"Iron Sword":          30,
	"Shortbow":            25,
	"Longbow":             45,
	"Wand of Sparks":      35,
	"Leather Armor":       20,
	"Chain Mail":          45,
	"Leather Cap":         10,
	"Iron Helmet":         28,
	"Iron Shield":         22,
	"Leather Leggings":    15,
	"Leather Boots":       12,
	"Leather Cape":        18,
	"Ring of Vitality":    50,
	"Ring of Power":       50,
}

var merchantTiers = [][]string{
	// tier 0: floors 1-3
	{
		"Health Potion", "Arrow Bundle", "Dagger", "Scroll of Teleport",
		"Leather Cap", "Leather Boots", "Potion of Strength",
	},
	// tier 1: floors 4-6
	{
		"Health Potion", "Greater Health Potion", "Iron Sword", "Shortbow",
		"Leather Armor", "Iron Shield", "Scroll of Protection",
		"Potion of Fortitude", "Barbed Arrows", "Wand of Sparks",
	},
	// tier 2: floors 7+
	{
		"Greater Health Potion", "Longbow", "Chain Mail", "Iron Helmet",
		"Ring of Vitality", "Ring of Power", "Wand of Sparks",
		"Scroll of Protection", "Potion of Fortitude", "Barbed Arrows",
	},
}

func generateMerchantStock(floor int, r *rand.Rand) []MerchantItem {
	tier := 0
	if floor >= 7 {
		tier = 2
	} else if floor >= 4 {
		tier = 1
	}
	pool := merchantTiers[tier]

	// Shuffle pool and pick 5-7 items.
	shuffled := make([]string, len(pool))
	copy(shuffled, pool)
	r.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })

	count := 5 + r.IntN(3)
	if count > len(shuffled) {
		count = len(shuffled)
	}

	stock := make([]MerchantItem, count)
	for i := 0; i < count; i++ {
		name := shuffled[i]
		price := itemPrices[name]
		if price == 0 {
			price = 20
		}
		stock[i] = MerchantItem{Name: name, Price: price}
	}
	return stock
}
