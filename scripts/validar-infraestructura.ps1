#requires -Version 5.1
$ErrorActionPreference = 'Stop'
$raiz = Split-Path $PSScriptRoot
Push-Location $raiz
try {
    $informe = Join-Path $raiz '.artifacts/infraestructura.json'
    New-Item -ItemType Directory -Force (Split-Path $informe) | Out-Null
    $sha = git rev-parse HEAD
    if ($LASTEXITCODE -ne 0) { throw 'No se pudo identificar el commit.' }
    $resultado = [ordered]@{
        fechaUTC = [DateTime]::UtcNow.ToString('o')
        commit = $sha
        correcto = $false
        controles = [ordered]@{}
    }
    try {
        docker compose config --quiet
        if ($LASTEXITCODE -ne 0) { throw 'Comprueba Docker Compose y las variables de entorno.' }
        $resultado.controles['compose'] = 'OK'
        foreach ($servicio in 'postgres','migrate','identidad','backend','frontend') {
            $id = docker compose ps --all --quiet $servicio
            if ($LASTEXITCODE -ne 0 -or !$id) { throw "Falta el contenedor de $servicio." }
            $estado = docker inspect --format '{{json .State}}' $id
            if ($LASTEXITCODE -ne 0) { throw "No se pudo consultar $servicio." }
            $estado = $estado | ConvertFrom-Json
            $resultado.controles[$servicio] = "$($estado.Status) $($estado.Health.Status) exit=$($estado.ExitCode)"
            if ($servicio -eq 'migrate') {
                if ($estado.Status -ne 'exited' -or $estado.ExitCode -ne 0) { throw 'Migraciones pendientes o fallidas.' }
            } elseif ($estado.Status -ne 'running' -or ($servicio -ne 'frontend' -and $estado.Health.Status -ne 'healthy')) {
                throw "Servicio sin disponibilidad: $servicio."
            }
        }
        foreach ($url in 'http://127.0.0.1:5171/healthz','http://127.0.0.1:5171/readyz','http://127.0.0.1:5170/') {
            $respuesta = Invoke-WebRequest -UseBasicParsing -Uri $url -TimeoutSec 10 -MaximumRedirection 0
            $resultado.controles[$url] = $respuesta.StatusCode
            if ($respuesta.StatusCode -ne 200) { throw "Se esperaba HTTP 200 en $url." }
        }
        $resultado.correcto = $true
    } catch {
        $resultado.error = $_.Exception.Message
        throw
    } finally {
        [IO.File]::WriteAllText($informe, ($resultado | ConvertTo-Json -Depth 4), [Text.UTF8Encoding]::new($false))
        Write-Host "Informe: $informe"
    }
    Write-Host 'Compose, servicios, migraciones y endpoints disponibles.'
} finally {
    Pop-Location
}
