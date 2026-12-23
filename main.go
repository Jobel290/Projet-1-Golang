package main

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
)

type Mesure struct {
	tension float64
	courant float64
	temps   float64
}

func calculerResistance(m Mesure) float64 {
	return math.RoundToEven(m.tension / m.courant)
}

func puissance(m Mesure) float64 {
	return math.RoundToEven(m.tension * m.courant)
}

func TrouverPuissance(m []Mesure) float64 {
	var liste []float64
	for _, v := range m {
		liste = append(liste, puissance(v))
	}
	sort.Float64s(liste)
	return liste[len(liste)-1]
}

func TrouverTensionMoy(m []Mesure) float64 {
	var rep float64
	for _, v := range m {
		rep += v.tension
	}
	return rep / (float64(len(m)))
}

func Superieur5W(m []Mesure) int {
	var nbr int
	for _, v := range m {
		if puissance(v) >= 5 {
			nbr++
		}
	}
	return nbr
}

func CreationMesure(n int) []Mesure {
	var liste []Mesure
	for range n {
		var x Mesure
		x.tension = float64(rand.Intn(20))
		x.courant = float64(rand.Intn(20))
		x.temps = float64(rand.Intn(20))
		liste = append(liste, x)
	}
	return liste
}
func ImprimerDonnees(m []Mesure) {
	fmt.Printf("   ----------------------\n")
	for _, v := range m {
		fmt.Printf("Voici les donnees: %v V, %v A, %v s\n", v.tension, v.courant, v.temps)
		fmt.Printf("La resistance est %v ohm \n", calculerResistance(v))
		fmt.Printf("La puissance est %v W \n \n", puissance(v))
	}
	fmt.Printf("La puissance la plus grande est : %v W\n", TrouverPuissance(m))
	fmt.Printf("La tension moyenne est : %v V \n", TrouverTensionMoy(m))
	fmt.Printf("Nbr de mesure qui sont superieur a 5W : %v \n", Superieur5W(m))
}
func main() {
	// mesures := []Mesure{
	// 	{12.0, 0.5, 0.0},
	// 	{5.0, 0.2, 1.0},
	// 	{9.0, 0.3, 2.0},
	// 	{3.3, 0.1, 3.0},
	// 	{24.0, 1.2, 4.0},
	// }
	mesures := CreationMesure(5)
	ImprimerDonnees(mesures)
}
