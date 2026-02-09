package power

func Power(number int, pow int) int {
	res := number

	for i := 1; i < pow; i++ {
		res *= number
	}

	return res
}
