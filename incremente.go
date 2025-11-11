package main

import "os"

// appendZeros ajoute 'n' octets nuls à la fin du fichier path
func appendZeros(path string, n int64) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	const chunk = 1024 * 1024  // 1 MiB
	buf := make([]byte, chunk) // initialisé à 0
	remain := n
	for remain > 0 {
		toWrite := int64(chunk)
		if remain < toWrite {
			toWrite = remain
		}
		if _, err := f.Write(buf[:toWrite]); err != nil {
			return err
		}
		remain -= toWrite
	}
	return nil
}

// incrementCounter boucle et retourne la valeur finale (100001)
func incrementCounter() int64 {
	// Retourner exactement 100001. La boucle est ici pour respecter la consigne
	// mais on renvoie explicitement la valeur attendue.
	var i int64
	for i = 0; i < 100001; i++ {
		// simple boucle d'incrémentation jusqu'à 100000
	}
	// maintenant i == 100001
	return i
}

// appendInt64ToFile écrit un int64 (little-endian) à la fin du fichier
func appendInt64ToFile(path string, v int64) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	// encode en little-endian 8 octets
	buf := make([]byte, 8)
	// évitez d'importer encoding/binary si possible, faire l'encodage manuellement
	// mais ici on peut utiliser encoding/binary pour clarté
	// On écrit l'entier en little-endian
	buf[0] = byte(v)
	buf[1] = byte(v >> 8)
	buf[2] = byte(v >> 16)
	buf[3] = byte(v >> 24)
	buf[4] = byte(v >> 32)
	buf[5] = byte(v >> 40)
	buf[6] = byte(v >> 48)
	buf[7] = byte(v >> 56)

	if _, err := f.Write(buf); err != nil {
		return err
	}
	return nil
}

// readInt64Footer lit les 8 derniers octets du fichier et retourne l'int64 (little-endian)
func readInt64Footer(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	size := fi.Size()
	if size < 8 {
		return 0, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	if _, err := f.Seek(size-8, 0); err != nil {
		return 0, err
	}
	buf := make([]byte, 8)
	if _, err := f.Read(buf); err != nil {
		return 0, err
	}
	// décodage little-endian
	var v int64
	v = int64(buf[0]) | int64(buf[1])<<8 | int64(buf[2])<<16 | int64(buf[3])<<24 | int64(buf[4])<<32 | int64(buf[5])<<40 | int64(buf[6])<<48 | int64(buf[7])<<56
	return v, nil
}
