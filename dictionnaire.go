package main

import (
	//"fmt"
	"bufio"
	"os"
	"strings"
)

func Dictionnaire(filename string) ([]string, error) {

	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var templates []string
	scanner := bufio.NewScanner(file)
	currentTemplate := ""

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if currentTemplate != "" {
				templates = append(templates, currentTemplate)
				currentTemplate = ""
			}
		} else {
			currentTemplate += line + "\n"
		}
	}

	if currentTemplate != "" {
		for _, template := range templates {
			// Supprimer les sauts de ligne
			template = strings.Replace(template, " ", "", -1)

		}
		templates = append(templates, currentTemplate)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	//fmt.Print(templates)

	return templates, nil
}
