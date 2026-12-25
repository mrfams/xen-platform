Add-Type -AssemblyName System.Drawing

$root = Join-Path $PSScriptRoot "..\app\src\main\res"
$densities = @{ "mdpi" = 48; "hdpi" = 72; "xhdpi" = 96; "xxhdpi" = 144; "xxxhdpi" = 192 }
$indigo = [System.Drawing.ColorTranslator]::FromHtml("#4F52E3")
$lime = [System.Drawing.ColorTranslator]::FromHtml("#D9F36A")
$white = [System.Drawing.Color]::White

function New-RoundedPath([float]$x, [float]$y, [float]$w, [float]$h, [float]$r) {
    $p = New-Object System.Drawing.Drawing2D.GraphicsPath
    $d = $r * 2
    $p.AddArc($x, $y, $d, $d, 180, 90)
    $p.AddArc($x + $w - $d, $y, $d, $d, 270, 90)
    $p.AddArc($x + $w - $d, $y + $h - $d, $d, $d, 0, 90)
    $p.AddArc($x, $y + $h - $d, $d, $d, 90, 90)
    $p.CloseFigure()
    return $p
}

function Draw-Mark($g, [float]$size, [bool]$round) {
    $g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
    $g.Clear([System.Drawing.Color]::Transparent)
    if ($round) {
        $b = New-Object System.Drawing.SolidBrush($indigo)
        $g.FillEllipse($b, 0, 0, $size, $size)
    } else {
        $bg = New-RoundedPath 0 0 $size $size ($size * 0.22)
        $b = New-Object System.Drawing.SolidBrush($indigo)
        $g.FillPath($b, $bg)
    }
    $w = New-Object System.Drawing.SolidBrush($white)
    $l = New-Object System.Drawing.SolidBrush($lime)
    $s = $size / 108.0
    $g.FillRectangle($w, 37 * $s, 31 * $s, 9 * $s, 46 * $s)
    $g.FillRectangle($w, 37 * $s, 31 * $s, 33 * $s, 9 * $s)
    $g.FillRectangle($w, 37 * $s, 49 * $s, 25 * $s, 9 * $s)
    $g.FillEllipse($l, (66 - 5.5) * $s, (63 - 5.5) * $s, 11 * $s, 11 * $s)
}

foreach ($kv in $densities.GetEnumerator()) {
    $dir = Join-Path $root ("mipmap-" + $kv.Key)
    New-Item -ItemType Directory -Force -Path $dir | Out-Null
    foreach ($round in @($false, $true)) {
        $size = $kv.Value
        $bmp = New-Object System.Drawing.Bitmap($size, $size, [System.Drawing.Imaging.PixelFormat]::Format32bppArgb)
        $g = [System.Drawing.Graphics]::FromImage($bmp)
        Draw-Mark $g $size $round
        $name = if ($round) { "ic_launcher_round.png" } else { "ic_launcher.png" }
        $bmp.Save((Join-Path $dir $name), [System.Drawing.Imaging.ImageFormat]::Png)
        $g.Dispose()
        $bmp.Dispose()
    }
    Write-Output ("icons " + $kv.Key)
}
