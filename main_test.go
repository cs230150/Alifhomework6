package main

import (
	"fmt"
	implement "homework6/product"
)

func ExampleMonthlyPayment() {
	p := implement.Product{
		Id:     7291,
		Name:   "iPhone 15 Pro Max",
		Price:  12330000,
		Months: 12,
	}
	if !implement.ValidateMonths(p.Months) {
		fmt.Printf("Error: period of installment should be from 3 to 24 months")
		return
	}

	implement.ProductPrint(p)
	//Output:
	// ======== Alif Shop =========
	//Id: 7291
	//Product: iPhone 15 Pro Max
	//Price: 12330000
	// installment plan for 12 months
	//For month: 1027500
	// =============================

}
