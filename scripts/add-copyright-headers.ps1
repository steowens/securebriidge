# PowerShell script to add copyright headers to all Go files
# Use this on Windows

$Year = Get-Date -Format "yyyy"
$Author = "Steve"  # Change this to your name/organization

$Header = @"
// Copyright (c) $Year $Author
//
// This file is part of SecureBridge.
//
// SecureBridge is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// SecureBridge is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with SecureBridge. If not, see <https://www.gnu.org/licenses/>.

"@

function Add-CopyrightHeader {
    param (
        [string]$FilePath
    )

    # Check if file already has copyright header
    $firstLine = Get-Content $FilePath -First 1
    if ($firstLine -match "Copyright") {
        Write-Host "Skipping $FilePath (already has copyright header)" -ForegroundColor Yellow
        return
    }

    # Read original content
    $content = Get-Content $FilePath -Raw

    # Prepend header
    $newContent = $Header + $content

    # Write back to file
    Set-Content -Path $FilePath -Value $newContent -NoNewline

    Write-Host "Added header to $FilePath" -ForegroundColor Green
}

Write-Host "Adding copyright headers to Go files..." -ForegroundColor Cyan
Write-Host ""

# Find all .go files
Get-ChildItem -Path . -Filter "*.go" -Recurse -File | ForEach-Object {
    # Skip vendor and bin directories
    if ($_.FullName -notmatch "\\vendor\\" -and $_.FullName -notmatch "\\bin\\") {
        Add-CopyrightHeader -FilePath $_.FullName
    }
}

Write-Host ""
Write-Host "Done! Copyright headers added." -ForegroundColor Green
Write-Host ""
Write-Host "Note: Review the changes with 'git diff' before committing." -ForegroundColor Yellow
