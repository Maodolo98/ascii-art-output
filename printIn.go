package main

import (
	"fmt"
	"os"
	"strings"
)

func PrintTerm(s string, tab map[rune][]string) {

	var lines []string

	lines = strings.Split(strings.ReplaceAll(s, "\\n", "\n"), "\n")

	for _, line := range lines {
		//verify if line is vide

		// if len(line) < 1 {
		// 	if i != len(lines)-1 {
		// 		fmt.Println()
		// 	} else {
		// 		if string(lines[i-1])!=""{
		// 			fmt.Println()
		// 		}

		// 		return
		// 	}
		// 	continue
		//
		if line == "" {
			fmt.Println()
			continue
		}
		{
			//Parcour chaque ligne d map avec comme taille max 8
			spc := false
			//Parcourir chaque ligne du caractère

			for _, x := range line {
				if x < ' ' || x > '~' {
					spc = true
				}

			}
			if spc {
				fmt.Println("Presence d'un caractere non supporté")
				os.Exit(0)
			}

			for j := 0; j < 8; j++ {
				//Parcourir chaque ligne du caractère
				for _, x := range line {
					fmt.Print(tab[x][j])
				}
				fmt.Println()

			}

		}
	}
}

// func PrintArt(text string, map[rune]string) {
// 	// ch := []rune(s)
// 	// dict, _ := Read("standard.txt")
// 	// var tab []string
// 	// var sortie string
// 	// for _, x := range ch {
// 	// 	tab = append(tab, dict[x])
// 	// }
// 	// sortie = strings.Join(tab, "")

// 	// fmt.Print(sortie)

// }
