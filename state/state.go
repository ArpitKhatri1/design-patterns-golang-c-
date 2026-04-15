package main

import (
	"context"
	"fmt"
	"net/http"
)

//////////////////////////////
// CONTEXT KEY (SAFE)
//////////////////////////////

type contextKey string

const userKey contextKey = "user"

//////////////////////////////
// STATE INTERFACE
//////////////////////////////

type OrderState interface {
	Pay(o *Order)
	Ship(o *Order)
	Cancel(o *Order)
	Status() string
}

//////////////////////////////
// ORDER (CONTEXT)
//////////////////////////////

type Order struct {
	state OrderState
}

func NewOrder() *Order {
	return &Order{state: CreatedState{}}
}

// “Hey current state, YOU decide what to do with this order”
func (o *Order) Pay()    { o.state.Pay(o) } //We pass o because the state needs to modify the SAME order instance
func (o *Order) Ship()   { o.state.Ship(o) }
func (o *Order) Cancel() { o.state.Cancel(o) }
func (o *Order) Status() string {
	return o.state.Status()
}

//////////////////////////////
// STATES
//////////////////////////////

// 🟢 Created
type CreatedState struct{}

func (s CreatedState) Pay(o *Order) {
	fmt.Println("Payment successful → moving to Paid")
	o.state = PaidState{}
}

func (s CreatedState) Ship(o *Order) {
	fmt.Println("❌ Cannot ship before payment")
}

func (s CreatedState) Cancel(o *Order) {
	fmt.Println("Order cancelled")
	o.state = CancelledState{}
}

func (s CreatedState) Status() string { return "Created" }

// 🟡 Paid
type PaidState struct{}

func (s PaidState) Pay(o *Order) {
	fmt.Println("Already paid")
}

func (s PaidState) Ship(o *Order) {
	fmt.Println("Order shipped → moving to Shipped")
	o.state = ShippedState{}
}

func (s PaidState) Cancel(o *Order) {
	fmt.Println("Refund initiated → moving to Cancelled")
	o.state = CancelledState{}
}

func (s PaidState) Status() string { return "Paid" }

// 🔵 Shipped
type ShippedState struct{}

func (s ShippedState) Pay(o *Order) {
	fmt.Println("Already paid")
}

func (s ShippedState) Ship(o *Order) {
	fmt.Println("Already shipped")
}

func (s ShippedState) Cancel(o *Order) {
	fmt.Println("❌ Cannot cancel after shipping")
}

func (s ShippedState) Status() string { return "Shipped" }

// 🔴 Cancelled
type CancelledState struct{}

func (s CancelledState) Pay(o *Order) {
	fmt.Println("❌ Cannot pay cancelled order")
}

func (s CancelledState) Ship(o *Order) {
	fmt.Println("❌ Cannot ship cancelled order")
}

func (s CancelledState) Cancel(o *Order) {
	fmt.Println("Already cancelled")
}

func (s CancelledState) Status() string { return "Cancelled" }

//////////////////////////////
// OAUTH MIDDLEWARE (DECORATOR)
//////////////////////////////

func OAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		token := r.Header.Get("Authorization")
		if token != "valid-token" {
			http.Error(w, "Unauthorized ❌", http.StatusUnauthorized)
			return
		}

		// attach user to context
		ctx := context.WithValue(r.Context(), userKey, "user-123")

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

//////////////////////////////
// GLOBAL ORDER (for demo)
//////////////////////////////

var order = NewOrder()

//////////////////////////////
// HANDLERS (USER ACTIONS)
//////////////////////////////

func PayHandler(w http.ResponseWriter, r *http.Request) {
	order.Pay()
	fmt.Fprintf(w, "Status: %s\n", order.Status())
}

func ShipHandler(w http.ResponseWriter, r *http.Request) {
	order.Ship()
	fmt.Fprintf(w, "Status: %s\n", order.Status())
}

func CancelHandler(w http.ResponseWriter, r *http.Request) {
	order.Cancel()
	fmt.Fprintf(w, "Status: %s\n", order.Status())
}

func StatusHandler(w http.ResponseWriter, r *http.Request) {
	user := r.Context().Value(userKey)
	fmt.Fprintf(w, "User: %v | Order Status: %s\n", user, order.Status())
}

//////////////////////////////
// MAIN
//////////////////////////////

func main() {

	http.Handle("/pay", OAuthMiddleware(http.HandlerFunc(PayHandler)))
	http.Handle("/ship", OAuthMiddleware(http.HandlerFunc(ShipHandler)))
	http.Handle("/cancel", OAuthMiddleware(http.HandlerFunc(CancelHandler)))
	http.Handle("/status", OAuthMiddleware(http.HandlerFunc(StatusHandler)))

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}
