package internal



type DishReader interface{
	All() ([]Dish, error)
}



type Dish struct {
	ID          string
	Name        string
	PriceSantim int
	CostSantim  int
	IsFasting   bool
}

type MemoryStore struct{
	dishes []Dish
}



func NewDishStore() DishReader{
	// Database logic here
	return &MemoryStore{
		dishes: []Dish{
			{ID: "d1", Name: "Doro Wat", PriceSantim: 18500, IsFasting: false, CostSantim: 12000},
			{ID: "d2", Name: "Shiro", PriceSantim: 12000, IsFasting: true, CostSantim: 6000},
			{ID: "d3", Name: "Tibs", PriceSantim: 24000, IsFasting: false, CostSantim: 15000},
			{ID: "d4", Name: "Injera Basket", PriceSantim: 4500, IsFasting: true, CostSantim: 2000},
			{ID: "d5", Name: "Misir Wot", PriceSantim: 11000, IsFasting: true, CostSantim: 5500},
			{ID: "d6", Name: "Gomen", PriceSantim: 9500, IsFasting: true, CostSantim: 4000},
			{ID: "d7", Name: "Kitfo", PriceSantim: 26000, IsFasting: false, CostSantim: 17000},
			{ID: "d8", Name: "Bayeinetu", PriceSantim: 16000, IsFasting: true, CostSantim: 9000},
		},
	}
}




func (m *MemoryStore) All()([]Dish, error){
    return m.dishes, nil
}



