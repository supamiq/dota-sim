package main

import "fmt"

func applyDamage(hp *float64, dmg float64) {
	*hp = *hp - dmg
	if *hp < 0 {
		*hp = 0
	}
}

func executeIfBelow(hp *float64, threshold float64) bool {
	if threshold > *hp {
		*hp = 0
		return true
	} else {
		return false
	}
}

func recordDamage(meter map[string]float64, hero string, dmg float64) {
	meter[hero] = meter[hero] + dmg
}

func main() {
	pudgeHP := 475.0
	lionHP := 400.0
	dmg := 450.0
	hookDmg := 90.0

	meter := make(map[string]float64)

	applyDamage(&pudgeHP, dmg)
	applyDamage(&lionHP, hookDmg)
	recordDamage(meter, "Lion", dmg)
	recordDamage(meter, "Pudge", hookDmg)

	fmt.Printf("Lion HP: %.2f, Pudge HP: %.2f\n", lionHP, pudgeHP)
}
