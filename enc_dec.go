package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
)

func enc_dec(in string, out string, keyStr string, truncate int) {
	// 2) lire fichier
	data, err := os.ReadFile(in)
	if err != nil {
		fmt.Printf("Erreur lecture %s: %v\n", in, err)
		os.Exit(1)
	}

	var toWrite []byte

	// Si une troncature spécifiée et plus petite que la taille du fichier,
	// ne déchiffrer/écrire que les 'truncate' premiers octets.
	if truncate > 0 && truncate < len(data) {
		key := generateKeyBytes([]byte(keyStr), truncate)
		// xor seulement sur la portion utile
		xorInPlace(data[:truncate], key)
		toWrite = data[:truncate]
	} else {
		key := generateKeyBytes([]byte(keyStr), len(data))
		xorInPlace(data, key)
		toWrite = data
	}

	// 5) écrire résultat
	if err := os.WriteFile(out, toWrite, 0644); err != nil {
		fmt.Printf("Erreur écriture %s: %v\n", out, err)
		os.Exit(1)
	}

	// 6) affichage / vérification simple : hash
	// fmt.Println("OK :", filepath.Base(out))
	printFileHash(in, "hash: " + in)
	printFileHash(out, "hash: " + out)
	println()

}

// generateKeyBytes répète la clé courte pour couvrir la taille n
func generateKeyBytes(key []byte, n int) []byte {
	if n <= 0 {
		return []byte{}
	}
	if len(key) == 0 {
		// pas de clé fournie — retourner un slice de zéros
		return make([]byte, n)
	}
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = key[i%len(key)]
	}
	return out
}

// xorInPlace applique data[i] ^= key[i] (key doit être de la même longueur)
func xorInPlace(data []byte, key []byte) {
	// se protège si les longueurs diffèrent — utilise la plus petite
	m := len(data)
	if len(key) < m {
		m = len(key)
	}
	for i := 0; i < m; i++ {
		data[i] ^= key[i]
	}
}

// printFileHash calcule et affiche sha256 du fichier (utile pour vérifier)
func printFileHash(path string, label string) {
	b, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("%s: erreur lecture %s: %v\n", label, path, err)
		return
	}
	h := sha256.Sum256(b)
	fmt.Printf("%s: %s\n", label, hex.EncodeToString(h[:]))
}
