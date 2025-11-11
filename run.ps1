# Nettoyer l'écran
Clear-Host

# Supprimer les fichiers générés précédents s'ils existent
if (Test-Path "main.enc") {
    Remove-Item "main.enc"
}

if (Test-Path "main.dec.exe") {
    Remove-Item "main.dec.exe"
}

# Compiler et exécuter le programme avec main.exe comme argument
go build -o evasion.exe
if ($LASTEXITCODE -eq 0) {
    .\evasion.exe .\mal-track.exe
} else {
    Write-Host "Erreur lors de la compilation" -ForegroundColor Red
    exit 1
}