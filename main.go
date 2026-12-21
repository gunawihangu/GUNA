package main

import "fmt"

func halo(n int) int{
	if n == 0 {
		return 0
	}
	fmt.Println("Halo guys")
	return halo(n-1)
}

func jumlah (n int) int {

	if n == 0 {
		return 0
	}

	return n + jumlah(n-1)
}

func hitungDigit (n int) int {
	if n < 10 {
		return 1
	}
	return 1 + hitungDigit(n/10)
}

func main () {
	halo(1)
	fmt.Println("jumlah(17) =", jumlah(15))
	fmt.Println("hitungDigit(1234) =", hitungDigit(1234))
}







    



    