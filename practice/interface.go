package practice



import "fmt"



type CalculateArea interface {
	Area() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}




func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}




func RectangleArea() CalculateArea{
	return Rectangle{
		Width: 20,
		Height: 10,
	}
}





func main(){

	fmt.Println(RectangleArea().Area())
}