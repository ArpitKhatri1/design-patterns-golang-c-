package decorator

// allows extending the function dynamically without altersing tis internals

//decorator should not alter the interface of the object

//concrete component interface

type IPizza interface {
	getPrice() int
}

// concrete component
type VeggieMania struct {
}

func (p *VeggieMania) getPrice() int {
	return 15
}

// decorator
type TomatoTopping struct {
	pizza IPizza
}

// implements the same interface
func (c *TomatoTopping) getPrice() int { // based on the same interface method
	pizzaPrice := c.pizza.getPrice()
	return pizzaPrice + 7
}

//  pizza := &VeggieMania{}

//     //Add cheese topping
//     pizzaWithCheese := &CheeseTopping{
//         pizza: pizza,
//     }

//     //Add tomato topping
//     pizzaWithCheeseAndTomato := &TomatoTopping{
//         pizza: pizzaWithCheese,
//     }
