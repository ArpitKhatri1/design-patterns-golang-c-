package main

import (
	"fmt"
)

type PaymentBase struct {
	Name string
}

func (p PaymentBase) Log() { // if we need implementation of log to be different move it to interface
	fmt.Println("Processing payment via:", p.Name)
}

// stripe and razorpay will have log method
type Stripe struct {
	PaymentBase
}
type Razorpay struct {
	PaymentBase
}

//polymorphism

type PaymentProcessor interface {
	Pay(amount int) string
}

func (s Stripe) Pay(amount int) string {
	s.Log()
	return fmt.Sprintf("Paid %d using Stripe", amount)
}

func (r Razorpay) Pay(amount int) string {
	r.Log()
	return fmt.Sprintf("Paid %d using Razorpay", amount)
}

func ProcessPayment(p PaymentProcessor) {
	result := p.Pay(100)
	fmt.Println(result)
}

///////////////////////
// MAIN (Manual DI)
///////////////////////

func main() {
	// Manually create dependencies (no factory)
	stripe := Stripe{
		PaymentBase: PaymentBase{Name: "Stripe"},
	}

	razorpay := Razorpay{
		PaymentBase: PaymentBase{Name: "Razorpay"},
	}

	// Inject into function
	ProcessPayment(stripe)
	ProcessPayment(razorpay)
}
