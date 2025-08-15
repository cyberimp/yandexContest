package main

import (
	"math"
)

func main() {
	const N = 100_000_000_000

	var x, y, n int
	nsqrt := math.Sqrt(N)

	isPrime := make(map[int]struct{}, N)
	var ok bool
	for x = 1; float64(x) <= nsqrt; x++ {
		for y = 1; float64(y) <= nsqrt; y++ {
			n = 4*(x*x) + y*y
			if n <= N && (n%12 == 1 || n%12 == 5) {
				if _, ok = isPrime[n]; !ok {
					isPrime[n] = struct{}{}
				} else {
					delete(isPrime, n)
				}
			}
			n = 3*(x*x) + y*y
			if n <= N && n%12 == 7 {
				if _, ok = isPrime[n]; !ok {
					isPrime[n] = struct{}{}
				} else {
					delete(isPrime, n)
				}
			}
			n = 3*(x*x) - y*y
			if x > y && n <= N && n%12 == 11 {
				if _, ok = isPrime[n]; !ok {
					isPrime[n] = struct{}{}
				} else {
					delete(isPrime, n)
				}
			}
		}
	}

	for n = 5; float64(n) <= nsqrt; n++ {
		if _, ok = isPrime[n]; ok {
			for y = n * n; y < N; y += n * n {
				delete(isPrime, y)
			}
		}
	}

	isPrime[2] = struct{}{}
	isPrime[3] = struct{}{}

	// primes is now a slice that contains all the
	// primes numbers up to N

	// let's print them
}
