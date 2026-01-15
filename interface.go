package figuras

import "fmt"

type Geometria interface {
	area() float64
	perimetro() float64
}

// Método Medidas público
func Medidas(g Geometria) {
	fmt.Println("Medidas:", g)
	fmt.Println("Area:", g.area())
	fmt.Println("Perimetro:", g.perimetro())
}
