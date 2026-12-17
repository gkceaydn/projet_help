// Projet unique : ce fichier suffit. Le fichier go.mod n'est pas à écrire à la main,
// Go le génère. Dans un dossier contenant uniquement ce main.go :
//
//	go mod init doublons
//	go mod tidy     // télécharge github.com/texttheater/golang-levenshtein
//	go run .
package main

import (
	"fmt"
	"strings"
	"sync"
	"pinterest"
	"github.com/texttheater/golang-levenshtein/levenshtein" // lib externe
)

// Person représente une instance (une ligne du fichier).
// Flag vaut 0 si la ligne est conservée, -1 si elle est jugée trop proche d'une autre.
type Person struct {
	Prenom string
	Nom    string
	Flag   int
}

// normalize évite que la casse ou les espaces faussent la distance.
func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// Options de la lib : par défaut elle donne un coût de 2 à une substitution.
// On met 1 partout pour obtenir la distance de Levenshtein classique.
var lvOptions = func() levenshtein.Options {
	o := levenshtein.DefaultOptions
	o.SubCost = 1 // distance de Levenshtein classique
	return o
}()

// tooClose renvoie true si la distance de Levenshtein entre a et b est <= maxDist.
func tooClose(a, b string, maxDist int) bool {
	return levenshtein.DistanceForStrings([]rune(normalize(a)), []rune(normalize(b)), lvOptions) <= maxDist
}

// markDuplicates parcourt les personnes : pour chaque i non marquée, compare i avec
// TOUTES les suivantes (j > i) en parallèle via un pool de goroutines.
// Une personne j est marquée (-1) si son prénom ET son nom sont trop proches de ceux de i.
func markDuplicates(people []Person, maxDist, nbWorkers int) {
	for i := 0; i < len(people)-1; i++ {
		if people[i].Flag == -1 {
			continue // déjà éliminée : inutile de la comparer
		}

		jobs := make(chan int) // indices j à comparer avec i
		var wg sync.WaitGroup

		for w := 0; w < nbWorkers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := range jobs {
					if people[j].Flag == -1 {
						continue
					}
					if tooClose(people[i].Prenom, people[j].Prenom, maxDist) &&
						tooClose(people[i].Nom, people[j].Nom, maxDist) {
						// Chaque j n'est traité que par UNE goroutine dans ce tour => pas de data race.
						people[j].Flag = -1
					}
				}
			}()
		}

		for j := i + 1; j < len(people); j++ {
			jobs <- j
		}
		close(jobs)
		wg.Wait() // on attend la fin du tour i avant de passer à i+1
	}
}

func main() {
	people := []Person{
		{Prenom: "Jean", Nom: "Dupont"},
		{Prenom: "Marie", Nom: "Martin"},
		{Prenom: "Jean", Nom: "Dupond"},   // proche de Jean Dupont
		{Prenom: "Jeanne", Nom: "Durand"}, // prénom proche de Jean, mais nom différent
		{Prenom: "Marie", Nom: "Martins"}, // proche de Marie Martin
		{Prenom: "Paul", Nom: "Bernard"},
	}

	const (
		maxDist   = 2 // seuil : distance <= 2 = "trop proche"
		nbWorkers = 4 // taille du pool de goroutines

	)

	markDuplicates(people, maxDist, nbWorkers)

	for _, p := range people {
		fmt.Printf("%-8s %-8s -> %d\n", p.Prenom, p.Nom, p.Flag)
	}
}



//hello


