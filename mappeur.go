package main

import (
	"fmt"
	"os"
	"strings"
	//"strings"
)

func Mappeur() map[rune]string {
	dictio := make(map[rune]string)
	tab, error := Dictionnaire("standard.txt")
	for i := 0; i < len(tab); i++ {
		//tab[i] = strings.Trim(tab[i], "\n")
	}
	if error != nil {
		fmt.Println("Error template introuvable")
		fmt.Printf("error: %v\n", error)
		os.Exit(0)

	}
	j := 33
	for i := 'A'; i <= 'Z'; i++ {
		dictio[i] = tab[j]
		j++
	}
	k := 65
	for j := 'a'; j <= 'z'; j++ {
		dictio[j] = tab[k]
		k++
	}

	l := 16

	for c := '1'; c <= '9'; c++ {
		dictio[c] = tab[l]
		l++
	}

	return dictio
}

func Read(file string) (map[rune][]string, error) {
	var test bool = false
	ch := []string{"standard.txt", "shadow.txt", "thinkertoy.txt"}

	for _, x := range ch {
		if file == x {
			test = true
			break
		}
	}

	if test==false {
		fmt.Print("verifie le template")
		os.Exit(0)
	}


	input, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("Erreur de lecture %v", err)
	}

	tab := map[rune][]string{}

	rep := strings.ReplaceAll(string(input), "\r", "")
	div := strings.Split(rep, "\n")

	key := ' '
	lignes := []string{}

	for i, ligne := range div {
		if i==0{
			continue
		}

		if i%9 == 0 {
			lignes = append(lignes, ligne)
			tab[key] = lignes
			key++
			lignes = nil
		}
		if ligne != "" {
			lignes = append(lignes, ligne)
		}
	}
	return tab, nil
}