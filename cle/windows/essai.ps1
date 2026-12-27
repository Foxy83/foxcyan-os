# Essaie l'écriture sur des disques virtuels, avec l'ancienne version puis la nouvelle.
$ErrorActionPreference='Continue'; Set-Location $PSScriptRoot; $csc="$env:WINDIR\Microsoft.NET\Framework64\v4.0.30319\csc.exe"; $ref='/reference:System.Windows.Forms.dll,System.Drawing.dll,System.Management.dll'
& $csc /nologo /target:winexe /optimize+ /win32manifest:foxcyanos-usb.manifest /win32icon:foxcyanos.ico $ref /out:FoxcyanOS-Creation-Cle.exe FoxcyanOSUsb.cs Disque.cs; if($LASTEXITCODE){exit 1}
& $csc /nologo /target:exe /out:essai.exe Essai.cs Disque.cs; if($LASTEXITCODE){exit 1}
$iso="$PWD\img.iso"; $r=New-Object Random 5; $f=[IO.File]::Create($iso); $b=New-Object byte[] 1048576; for($i=0;$i -lt 900;$i++){$r.NextBytes($b);$f.Write($b,0,$b.Length)}; $f.Write($b,0,2048*3); $f.Close()
function Disque($nom,$mo){ $p="$PWD\$nom.vhd"; "create vdisk file=`"$p`" maximum=$mo type=fixed`nselect vdisk file=`"$p`"`nattach vdisk`nconvert mbr`ncreate partition primary size=300`nformat fs=fat32 quick label=PHOTOS`nassign`ncreate partition primary`nformat fs=ntfs quick label=DEUX`nassign" | diskpart | Out-Null; Start-Sleep 3; (Get-DiskImage $p).Number }
$n=Disque 'neuf' 2500; Write-Host "disque $n"; Get-Partition -DiskNumber $n | Format-Table PartitionNumber,DriveLetter,Size
Write-Host '--- nouvelle version'; .\essai.exe $iso $n
Write-Host '--- fichier ouvert sur la cle'; $n2=Disque 'ouvert' 2500; $l=(Get-Partition -DiskNumber $n2 | ? DriveLetter | select -Last 1).DriveLetter; $o=[IO.File]::Create("${l}:\ouvert.txt"); $o.WriteByte(1); $o.Flush(); .\essai.exe $iso $n2; try{$o.Close()}catch{}
Write-Host '--- trop petite'; $n3=Disque 'petit' 600; .\essai.exe $iso $n3
Write-Host '--- protegee'; "select vdisk file=`"$PWD\petit.vhd`"`ndetach vdisk" | diskpart | Out-Null; $n4=Disque 'protege' 1500; Set-Disk -Number $n4 -IsReadOnly $true; .\essai.exe $iso $n4
# fenetre
Start-Process .\FoxcyanOS-Creation-Cle.exe; Start-Sleep 9; Add-Type -AssemblyName System.Windows.Forms,System.Drawing; $s=[Windows.Forms.Screen]::PrimaryScreen.Bounds; $i=New-Object Drawing.Bitmap $s.Width,$s.Height; [Drawing.Graphics]::FromImage($i).CopyFromScreen(0,0,0,0,$i.Size); $i.Save("$PWD\photo.png"); exit 0
