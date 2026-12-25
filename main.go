package main

import (
	"fmt"
)

type Compte struct {
	nom        string
	solde      float64
	numero     int
	historique []float64
}

func deposer(compte *Compte, montant float64) {
	compte.solde += montant
	compte.historique = append(compte.historique, montant)
}

func retirer(compte *Compte, montant float64) {
	switch {
	case compte.solde < montant:
		fmt.Printf("Le montant a retirer est trop gros\n")
	default:
		compte.solde -= montant
		compte.solde -= montant
		compte.historique = append(compte.historique, -montant)
	}
}

func afficherHistorique(compte Compte) {
	fmt.Println(compte.historique)
	var total float64
	for _, v := range compte.historique {
		total += v
	}
	fmt.Println(total)
}

func calculerMoyenne(compte Compte) {
	var total float64
	for _, v := range compte.historique {
		total += v
	}
	fmt.Println(total / float64(len(compte.historique)))
}

func afficherCompte(compte Compte) {
	fmt.Printf("Nom du proprietaire : %v\n", compte.nom)
	fmt.Printf("Solde dans le compte : %v\n", compte.solde)
	fmt.Printf("Numero du compte : %v\n", compte.numero)
	fmt.Printf("Historique des transactions du compte : %v\n", compte.historique)
}

func main() {
	compte1 := Compte{"Joe", 3500.00, 25, []float64{}}
	deposer(&compte1, 250)
	retirer(&compte1, 100000)
	afficherHistorique(compte1)
	calculerMoyenne(compte1)
	afficherCompte(compte1)
}
