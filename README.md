# Evasion — projet pédagogique d'étude d'évasion / chiffrement

Ce dépôt contient un petit projet Go pédagogique conçu pour expérimenter des techniques simples de chiffrement/déchiffrement, d'ajout de padding, de temporisation et d'empaquetage. Il a pour objectif d'aider à comprendre certaines méthodes utilisées par des attaquants pour esquiver des contrôles (dans un cadre de laboratoire sécurisé et contrôlé).

IMPORTANT : n'exécutez aucun binaire produit par ce projet hors d'une machine virtuelle Windows isolée. Le code peut manipuler et exécuter des exécutables — ne testez que dans un environnement de labo sécurisé.

## Résumé fonctionnel
- Le programme principal (`evasion.exe`) :
  - chiffre un exécutable Windows fourni en argument (XOR simple, clé pédagogique), écrit un fichier `.enc`.
  - ajoute 101 MiB de padding (octets nuls) au `.enc`.
  - ajoute un "footer" 8-octets contenant la valeur entière 100001 (little-endian).
  - attend 101 secondes (compte à rebours affiché) puis déchiffre les `ogsize` premiers octets du `.enc` et écrit le fichier restauré `*.dec.exe`.
  - exécute le binaire restauré.

- Les utilitaires principaux :
  - `enc_dec.go` : chiffrement/déchiffrement XOR (avec option de troncature sur la portion utile).
  - `incremente.go` : fonctions d'augmentation (ajout de padding) et gestion du footer (écriture/lecture int64 little-endian).
  - `evasion.go` : orchestration (arguments, appels, timer, lecture footer, exécution du déchiffré).
  - `run.ps1` : script PowerShell d'exécution pour Windows.

## Arborescence (principale)
- `evasion.go` — logique principale.
- `enc_dec.go` — chiffrement/déchiffrement.
- `incremente.go` — appendZeros, incrementCounter, appendInt64ToFile, readInt64Footer.
- `run.ps1` — script PowerShell pour builder/exécuter (Windows).
- `test/` — exemples/tests.

## Contrat / Comportement attendu
- Entrée : chemin vers un binaire Windows `.exe`.
- Sortie :
  - `<name>.enc` — version chiffrée + padding + footer.
  - `<name>.dec.exe` — binaire restauré (devrait être bit-à-bit identique à l'original si tout est correct).
- Temporisation : le programme attend 101 secondes (affiche un compte à rebours) avant de procéder au déchiffrement et à l'exécution.
- Footer : un int64 (8 octets, little-endian) est écrit comme footer contenant la valeur `100001`.

## Construire (Windows / PowerShell)
Assurez-vous d'avoir Go installé (version compatible avec `go.mod`). Ouvrez PowerShell dans le dossier du projet.

```powershell
# build
go build -o evasion.exe

# exécuter (exemple avec main.exe)
.\evasion.exe .\test\main.exe

# si les policies PowerShell empêchent run.ps1 :
# powershell -ExecutionPolicy Bypass -File .\run.ps1
```

Le programme affichera le compte à rebours 101s puis procédera au déchiffrement et lancera le binaire restauré.

## Commandes utiles d'audit (PowerShell)
1. Hash avant chiffrement :
```powershell
Get-FileHash -Algorithm SHA256 .\test\main.exe
```

2. Lancer `evasion.exe` sur `main.exe` (voir plus haut).

3. Hash du déchiffré :
```powershell
Get-FileHash -Algorithm SHA256 .\test\main.dec.exe
```
Comparer les valeurs ; si identiques, la restauration est bit-à-bit identique.

4. Comparaison binaire :
Utilisé un logicielle de comparaison binaire comme HexEditor


5. Inspecter `.enc` dans un éditeur hex (HxD) pour voir le chiffré et le footer append ; on trouvera les 8 derniers octets représentant `100001` en little-endian. (pour etre sur à 100%, lane le sxript test.ps1 avec les dernieres hex du programme) 

## Audit checklist (questions de l'auditeur)
- "Open the student program in a Windows system and add as argument a simple program (main.exe)" — `evasion.exe` prend un argument et fonctionne ainsi.
- "Compare the hash with a checker, before and after binary encryption" — utiliser `Get-FileHash` et comparer le hash original vs `*.dec.exe`.
- "Has the signature of the binary argument been modified by the student's program?" — si `*.dec.exe` est bit-à-bit identique au fichier original, la signature Authenticode (si présente) doit être valide ; sinon la signature est cassée.
- "Open the program with a hex editor or disassembler and compare binary argument before and after binary encryption" — le binaire `.enc` est chiffré, donc différent ; le `.dec.exe` devrait être identique au binaire original.
- "Has the form of the program been modified?" — vérifier headers PE/sections avec `dumpbin` / `dumpbin /headers` ou un disassembler.
- "Launch the program that has just been encrypted. Does it run normally after 101 seconds?" — le programme orchestre la pause 101s, puis restaure et exécute le binaire ; vérifier comportement; testez dans une VM.

## Design choices et alternatives
Deux approches possibles :

1) Wrapper/orchestrator (implémentation actuelle)
- `evasion.exe` orchestre : crée `.enc`, ajoute padding/footer, puis après timer restaure `.dec.exe` et l'exécute.
- Simplicité, facile à auditer.

2) Stub self-extracting (option avancée)
- Créer un stub PE exécutable qui contient en append le payload chiffré + métadonnées ; exécution du stub déclenche le déchiffrement/temps puis exécution du payload.
- Rend `.enc` autonome exécutable (ce que l'auditeur pourrait avoir supposé), mais beaucoup plus complexe et sensible (ressemble à des techniques d'embedding/packers utilisées par des malwares).

Je peux implémenter l'Option 2 si vous le souhaitez, mais je vous avertis des risques et du besoin d'un labo isolé.

## Fichiers et responsabilités (détaillé)
- `evasion.go` :
  - lecture des arguments
  - appel `enc_dec` pour chiffrer (truncate=0 pour écrire tout)
  - calcul de `ogsize` via `os.Stat`
  - appel `appendZeros(enc, 101*1024*1024)`
  - appel `incrementCounter()` puis `appendInt64ToFile(enc, counter)` (footer)
  - afficher le footer via `readInt64Footer(enc)` (utile pour l'audit)
  - affichage d'un compte à rebours 101s (mise à jour chaque seconde)
  - appel `enc_dec(enc, dec, DefaultKey, ogsize)` pour restaurer uniquement la portion originale
  - exécution du `dec` restauré via `exec.Command`.

- `enc_dec.go` : fonction `enc_dec(in,out,keyStr,truncate int)` qui :
  - lit `in` en mémoire
  - génère clé étendue et applique XOR
  - si `truncate>0` et < taille, ne déchiffre/écrit que les `truncate` octets
  - écrit le résultat dans `out`

- `incremente.go` :
  - `appendZeros(path, n)` — ajoute n octets nuls en append
  - `incrementCounter()` — boucle et retourne 100001
  - `appendInt64ToFile(path, v)` — ajoute 8 octets little-endian
  - `readInt64Footer(path)` — lit les 8 derniers octets et retourne l'int64

## Tests recommandés (rapide)
1. Test de fonctionnalité (petit binaire test) :
  - Utiliser un exe petit (ou `test/test.go` compilé en exe) pour tests rapides.
  - Vérifier hash avant/après et footer.

2. Test mémoire / flux :
  - Si vous allez traiter des exécutables très volumineux, envisager de convertir `enc_dec` en lecture par blocs (streaming) plutôt que `os.ReadFile`.

## Développement / flags utiles
- Si vous voulez pouvoir accélérer le dev sans attendre 101s, je peux ajouter un flag `--dev` ou une variable d'environnement (`EVASION_DEV=1`) pour raccourcir le timer (ex : 5s).
- Je peux aussi ajouter un mode "rapport" qui calcule et écrit dans un fichier `audit_report.txt` : hash original, hash restauré, footer, résultat signature. Utile pour produire un livrable d'audit.

## Sécurité et éthique
- Ce projet montre des techniques de manipulation binaire qui peuvent être utilisées à des fins malveillantes. N'utilisez ces outils que dans un but pédagogique et uniquement dans un environnement contrôlé (VM Windows isolée).
- Ne diffusez pas d'exécutables produits à l'extérieur de votre laboratoire.

## Prochaines étapes possibles (je peux implémenter)
- Ajouter `--dev` pour bypass/raccourcir timer (pour tests rapides).
- Ajouter mode `--report` qui génère un rapport d'audit (hashes, footer, résultats signature).
- Implémenter un stub self-extracting exécutable (si vous voulez que le `.enc` soit autonome exécutable).
- Améliorer `enc_dec` pour fonctionner en streaming (lecture/XOR par blocs) pour très gros fichiers.

Si vous voulez que je crée l'une de ces options, dites laquelle et je l'implémente (je compilerai et testerai automatiquement ici).

---
