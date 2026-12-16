$ErrorActionPreference='Stop'
Set-Location (Split-Path $PSScriptRoot)
. ./scripts/activar.ps1
$ruta=Join-Path (Get-Location) ('.artifacts/gitleaks-'+[guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Force $ruta | Out-Null
Push-Location $ruta
try{
 git init -q
 git config user.name 'Prueba local'
 git config user.email 'prueba@example.invalid'
 $aws='AKIA'+(-join (1..16 | ForEach-Object {[char](Get-Random -Minimum 65 -Maximum 91)}))
 $utf8=[Text.UTF8Encoding]::new($false)
 [IO.File]::WriteAllText((Join-Path $ruta 'secreto-sintetico.txt'),"aws_access_key_id=$aws`n",$utf8)
 git add secreto-sintetico.txt
 $hook="#!/bin/sh`nexec gitleaks protect --staged --redact --no-banner`n"
 [IO.File]::WriteAllText((Join-Path $ruta '.git/hooks/pre-commit'),$hook,[Text.UTF8Encoding]::new($false))
 $preferencia=$ErrorActionPreference
 try {
  $ErrorActionPreference='Continue'
  $salida=git commit -m 'test: bloquear secreto sintetico' 2>&1
  $codigo=$LASTEXITCODE
 } finally { $ErrorActionPreference=$preferencia }
 [IO.File]::WriteAllLines((Join-Path $ruta 'resultado.log'),[string[]]$salida,$utf8)
 if($codigo -eq 0){throw 'El hook permite confirmar un secreto de prueba'}
 if(($salida -join "`n") -notmatch 'leaks found'){throw 'El commit falla por una causa distinta a Gitleaks'}
 Write-Host 'Correcto: pre-commit bloquea el secreto de prueba. Log redactado en .artifacts.'
}finally{Pop-Location}
