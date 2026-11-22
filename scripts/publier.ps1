#Requires -Version 7.2
[CmdletBinding()]
param(
    [switch]$VerifierSeulement,
    [ValidateRange(1, 120)][int]$AttenteCIMinutes = 20
)

$ErrorActionPreference = 'Stop'
$repo = 'Cromca/forum-souleu-scalingo'
$scalingo = 'git@ssh.osc-fr1.scalingo.com:forum-souleu-fuentes.git'
$health = 'https://forum-souleu-fuentes.osc-fr1.scalingo.io/health'
$root = Split-Path -Parent $PSScriptRoot
$ciDeadline = $null

# Les commandes de consultation sont elles aussi bornées en cas de panne réseau.
function Invoke-Tool([string]$Name, [string[]]$Arguments, [int]$Timeout = 120) {
    if ($ciDeadline) {
        $Timeout = [Math]::Min($Timeout, [Math]::Ceiling(($ciDeadline - [datetime]::UtcNow).TotalSeconds))
        if ($Timeout -le 0) { throw 'Délai de vérification CI dépassé. Aucune publication.' }
    }
    $info = [Diagnostics.ProcessStartInfo]::new()
    $info.FileName = (Get-Command $Name -CommandType Application -ErrorAction Stop | Select-Object -First 1).Source
    $info.WorkingDirectory = $root
    $info.UseShellExecute = $false
    $info.RedirectStandardOutput = $true
    $info.RedirectStandardError = $true
    foreach ($arg in $Arguments) { $info.ArgumentList.Add($arg) }
    $proc = [Diagnostics.Process]::Start($info)
    try {
        $out = $proc.StandardOutput.ReadToEndAsync()
        $err = $proc.StandardError.ReadToEndAsync()
        if (-not $proc.WaitForExit($Timeout * 1000)) {
            $proc.Kill($true)
            throw "$Name a dépassé le délai de $Timeout secondes."
        }
        $result = $out.GetAwaiter().GetResult().TrimEnd()
        $diagnostic = $err.GetAwaiter().GetResult().TrimEnd()
        if ($proc.ExitCode -ne 0) { throw "$Name a échoué (code $($proc.ExitCode)). $diagnostic $result" }
        return $result
    } finally { $proc.Dispose() }
}

function Get-RemoteMain([string]$Remote = 'origin') {
    $ref = Invoke-Tool git @('ls-remote', $Remote, 'refs/heads/main')
    if (!$ref -and $Remote -eq $scalingo) { return '' }
    if ($ref -notmatch '^(?<sha>[0-9a-f]{40})\s+refs/heads/main$') { throw "Branche distante main introuvable sur $Remote." }
    return $Matches.sha
}

function Test-MarkdownOnly([string]$From, [string]$To) {
    if ($From -eq $To) { return $false }
    $files = Invoke-Tool git @('diff', '--name-only', '--no-renames', '-z', $From, $To, '--')
    $paths = @($files.Split([char]0, [StringSplitOptions]::RemoveEmptyEntries))
    return $paths.Count -gt 0 -and @($paths | Where-Object { $_ -cnotlike '*.md' }).Count -eq 0
}

if ((Invoke-Tool git @('branch', '--show-current')) -cne 'main') { throw 'Place-toi sur la branche main.' }
foreach ($mode in @('lecture', 'écriture')) {
    $argsGit = @('remote', 'get-url', '--all')
    if ($mode -eq 'écriture') { $argsGit += '--push' }
    $url = Invoke-Tool git ($argsGit + 'origin')
    if ($url -notmatch '^(?:https://github\.com/|git@github\.com:|ssh://git@github\.com/)Cromca/forum-souleu-scalingo(?:\.git)?/?\z') {
        throw "La destination origin en $mode doit être github.com/$repo."
    }
}
$sha = Invoke-Tool git @('rev-parse', '--verify', 'HEAD^{commit}')
$before = Get-RemoteMain
$docsOnly = $false
if ($before -ne $sha) {
    if ($VerifierSeulement) { throw 'La vérification seule exige que HEAD soit déjà sur origin/main.' }
    # L'historique distant doit être disponible pour comparer exactement ce push.
    [void](Invoke-Tool git @('fetch', '--no-tags', 'origin', 'refs/heads/main'))
    [void](Invoke-Tool git @('merge-base', '--is-ancestor', $before, $sha))
    $docsOnly = Test-MarkdownOnly $before $sha
    [void](Invoke-Tool git @('push', 'origin', "${sha}:refs/heads/main"))
}
if ($docsOnly) {
    Write-Host 'Seuls des fichiers Markdown ont changé. La CI ignore ce push et le site conserve sa version.'
    return
}

$timer = [Diagnostics.Stopwatch]::StartNew()
$budget = $AttenteCIMinutes * 60
$ciDeadline = [datetime]::UtcNow.AddMinutes($AttenteCIMinutes)
$list = @('run', 'list', '--repo', $repo, '--workflow', 'ci.yml', '--branch', 'main', '--event', 'push')
$checkPrevious = $before -eq $sha
while ($timer.Elapsed.TotalSeconds -lt $budget) {
    $remaining = [int][Math]::Ceiling($budget - $timer.Elapsed.TotalSeconds)
    $json = Invoke-Tool gh ($list + @('--commit', $sha, '--limit', '1', '--json', 'headSha,status,conclusion,url')) ([Math]::Min(30, $remaining))
    $run = @($json | ConvertFrom-Json -AsHashtable)[0]
    if ($run -and $run.headSha -ceq $sha -and $run.status -eq 'completed') {
        if ($run.conclusion -ne 'success') { throw "La CI a terminé avec le résultat $($run.conclusion). $($run.url)" }
        Write-Host "CI réussie pour $sha. $($run.url)"
        break
    }
    if (!$run -and $checkPrevious) {
        $checkPrevious = $false
        $parents = (Invoke-Tool git @('rev-list', '--parents', '-n', '1', $sha)).Split(' ')
        if ($parents.Count -gt 1 -and (Test-MarkdownOnly $parents[1] $sha)) {
            if ($VerifierSeulement) {
                $base = Invoke-Tool gh ($list + @('--status','success','--limit','1','--json','headSha','--jq','.[0].headSha // empty')) 30
            } else {
                $base = Get-RemoteMain $scalingo
            }
            if ($base) {
                [void](Invoke-Tool git @('merge-base','--is-ancestor',$base,$sha))
                if ($base -eq $sha -or (Test-MarkdownOnly $base $sha)) {
                    if ($VerifierSeulement) { Write-Host "Le code correspond au commit validé $base. Seule la documentation a changé." }
                    else { Write-Host "Le code est déjà publié sur Scalingo ($base). Aucun nouveau déploiement." }
                    return
                }
            }
        }
    }
    Start-Sleep -Seconds ([Math]::Min(5, [Math]::Max(0, $budget - $timer.Elapsed.TotalSeconds)))
}
if (-not $run -or $run.headSha -cne $sha -or $run.status -ne 'completed' -or $run.conclusion -ne 'success') {
    throw "Aucune CI push réussie pour $sha dans le délai de $AttenteCIMinutes minutes. Aucune publication."
}
$ciDeadline = $null
if ((Get-RemoteMain) -cne $sha) { throw 'origin/main a changé pendant la CI. Relance la commande depuis le nouveau main.' }
if ($VerifierSeulement) {
    Write-Host 'Vérification terminée. Aucun push effectué.'
    return
}
[void](Invoke-Tool git @('push', $scalingo, "${sha}:refs/heads/main") 1200)
$timer.Restart()
do {
    try {
        $state = Invoke-RestMethod -Uri $health -TimeoutSec 10
        if ($state.status -eq 'ok' -and $state.database -eq 'ok') {
            Write-Host "Publication terminée. Le forum et MySQL répondent sur $health"
            return
        }
    } catch { $lastHealthError = $_.Exception.Message }
    Start-Sleep -Seconds 4
} while ($timer.Elapsed.TotalSeconds -lt 90)
throw "Le push Scalingo est terminé, mais /health ne confirme pas MySQL. $lastHealthError"
