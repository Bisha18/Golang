package main

import (
	"fmt"
	"time"
)


// struct embedding

type customer struct {
	id   string
	name string
	email string
}

type order struct {
	id  string
	amount float32
	status string
	craetedAt time.Time
  customer customer
}

// reciever type

// func (o *order) changeStatus(status string) {
// 	o.status = status
// }

// func (o *order) getAmount() float32 {
// 	return o.amount
// }

// func newOrder(id string, amount float32) *order {
// 	return &order{
// 		id:        id,
// 		amount:    amount,
// 		status:    "pending",
// 		craetedAt: time.Now(),
// 	}
// }


func main(){
  //  order := order{
	// 	id :"1",
	// 	amount: 100.50,
	// 	status: "pending",
	// 	craetedAt: time.Now(),
	//  }
	//  order.changeStatus("completed")
	//  orderAmount := order.getAmount()
	//  fmt.Println("Order Amount:", orderAmount)
	//  fmt.Println(order)

	 order := order{
		id:        "1",
		amount:    100.50,
		status:    "pending",
		craetedAt: time.Now(),
		customer: customer{
			id:    "C1",
			name:  "John Doe",
			email: "",
		},
	 }
	 fmt.Println("Order ID:", order.id)
	 fmt.Println("Customer Name:", order.customer.name)
	 fmt.Println(order)
}