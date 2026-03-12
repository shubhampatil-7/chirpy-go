package main

import (
	"errors"
	"strings"
)

func handlerChirpValidation(chirp string) (bool, string, error) {

	const maxChirpLength = 140

	if len(chirp) > maxChirpLength {
		return false, "", errors.New("chirp too long")
	}
	clean_chirp := validateProfanity(chirp)

	return true, clean_chirp, nil

}

func validateProfanity(chirp string) string {
	badWords := map[string]struct{}{
		"kerfuffle": {},
		"sharbert":  {},
		"fornax":    {},
	}
	words := strings.Split(chirp, " ")
	for i, word := range words {
		loweredWord := strings.ToLower(word)
		if _, ok := badWords[loweredWord]; ok {
			words[i] = "****"
		}
	}
	cleaned := strings.Join(words, " ")
	return cleaned
}
