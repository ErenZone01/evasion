# Convertir les 8 bytes en int64
$hexString = "A1 86 01 00 00 00 00 00"
$bytes = ($hexString -split ' ' | ForEach-Object { [byte]"0x$_" })
$value = [BitConverter]::ToInt64($bytes, 0)
Write-Host "Valeur footer : $value"