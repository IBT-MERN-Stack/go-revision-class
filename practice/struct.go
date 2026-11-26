package practice

// import (
// 	"fmt"

// )

// // Dish can have ID, Name, Price, isFasting

// type Dish struct {
// 	ID          string
// 	Name        string
// 	PriceSantim int
// 	CostSantim  int
// 	IsFasting   bool
// }

// type Order struct {
// 	Items  []Dish
// 	Area   string
// 	isPaid bool
// 	TotalSantim int
// }



// func (o *Order) totalPrice() Order{
// 	total := 0
// 	for _, dish := range o.Items {
// 		total += dish.PriceSantim
// 	}
// 	o.TotalSantim = total
// 	return *o
// }




// func main() {

// 	order := &Order{
// 		Items: []Dish{
// 			{ID: "d1", Name: "Doro Wat", PriceSantim: 18500, IsFasting: false, CostSantim: 12000},
// 			{ID: "d2", Name: "Shiro", PriceSantim: 12000, IsFasting: true, CostSantim: 6000},
// 			{ID: "d3", Name: "Tibs", PriceSantim: 24000, IsFasting: false, CostSantim: 15000},
// 		},
// 		Area:   "Bole",
// 		isPaid: false,
// 		TotalSantim:0,
// 	}



// 	order.totalPrice()



// 	fmt.Printf("%+v \n", order)

// }
