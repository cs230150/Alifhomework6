package implement

import "fmt"

type ProductId int
type Price int
type Months int

type Product struct {
	Id     ProductId
	Name   string
	Price  int
	Months Months
}

func MonthlyPayment(p Product) int {
	return int(p.Price) / int(p.Months)
}
func ProductPrint(p Product) {
	fmt.Printf("======== Alif Shop =========\n")
	fmt.Printf("Id: %d\n", p.Id)
	fmt.Printf("Product: %s\n", p.Name)
	fmt.Printf("Price: %d\n", p.Price)
	fmt.Printf("installment plan for %d months\n", p.Months)
	fmt.Printf("For month: %d\n", MonthlyPayment(p))
	fmt.Printf("=============================\n")
}
func ValidateMonths(m Months) bool {
	if m < 3 || m > 24 {
		return false
	}
	return true
}
func ExampleMonthlyPayment() {
	product := Product{
		Id:     7291,
		Name:   "iPhone 15 Pro Max",
		Price:  12330000,
		Months: 12,
	}
	if !ValidateMonths(product.Months) {
		fmt.Printf("Error: period of installment should be from 3 to 24 months")
		return
	}

}
