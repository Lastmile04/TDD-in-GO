package arr

func Sum(numbers []int) int {
	sum := 0

	for _, val := range numbers {
		sum += val
	}
	return sum
}

func SumAll(numbersToSum ...[]int) []int {
	var sums []int
	for _, numbers := range numbersToSum {
		sums = append(sums, Sum(numbers))
	}

	return sums
}

func SumAllTails(numbersToGetTails ...[]int) []int {
	var tails []int
	for _, numbers := range numbersToGetTails {
		if len(numbers) == 0 {
			tails = append(tails, 0)
		} else {
			tails = append(tails, Sum(numbers[1:]))
		}
	}
	return tails
}
