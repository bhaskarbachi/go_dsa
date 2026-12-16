package dynamic

// sub problem solving happen again and agin.
// dynamic programming memoization technique: memorize result using map or other to store results
// which brings alog from exponetial space to N space
func Fib(n int, memo map[int]int) int {
	if n == 0 || n == 1 {
		return n
	}

	//not saved we compute other wise return value
	if _, ok := memo[n]; !ok {
		memo[n] = Fib(n-2, memo) + Fib(n-1, memo)
	}

	return memo[n]
}

// dynamic programming bottom up technqiue: recursion to loop which precent from solving same problem again and agian.
// which also brings algo from exponent space to N space.
func Fib2(n int) int {
	if n == 0 {
		return 0
	}

	a := 0
	b := 1
	for i := 1; i < n; i++ {
		temp := a
		a = b
		b = temp + a

	}

	return b
}
