package commission

func Calculate(amount int, isAlif bool) (int, int) {
	if isAlif {
		nalog := 0
		itogo := amount
		return nalog, itogo
	}

	nalog := amount * 29 / 10000
	itogo := amount + nalog

	return nalog, itogo
}
func IsValidAmount(amount int) bool {
	return amount >= 500 && amount <= 15000000
}
