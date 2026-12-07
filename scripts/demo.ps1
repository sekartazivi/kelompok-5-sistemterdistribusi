# Demo alur bisnis lengkap: 2 nasabah, 2 rekening, setoran, transfer (1 trace id).
# Pemakaian:  .\scripts\demo.ps1
param([string]$Base = $(if ($env:BASE_URL) { $env:BASE_URL } else { "http://localhost:8088" }))

$ErrorActionPreference = "Stop"
$Actor = "Zaki"

function New-Rid { [guid]::NewGuid().ToString() }
function New-H { param($Rid, $Extra) 
  $h = @{ "Content-Type" = "application/json"; "X-Actor" = $Actor; "X-Request-Id" = $Rid }
  if ($Extra) { $Extra.GetEnumerator() | ForEach-Object { $h[$_.Key] = $_.Value } }
  return $h
}
function Post-Json { param($Path, $Body, $Rid, $Extra)
  Invoke-RestMethod -Method Post -Uri "$Base$Path" -Headers (New-H $Rid $Extra) -Body ($Body | ConvertTo-Json -Depth 6)
}
function Get-Json { param($Path, $Rid = (New-Rid))
  Invoke-RestMethod -Method Get -Uri "$Base$Path" -Headers (New-H $Rid)
}

Write-Host "Gateway: $Base" -ForegroundColor Cyan

# 1. Login (tercatat di audit)
$loginRid = New-Rid
Post-Json "/api/audit/login" @{ actor = $Actor } $loginRid | Out-Null
Write-Host "[1] login sebagai $Actor  trace=$loginRid"

# 2. Dua nasabah baru
$acak = -join (1..10 | ForEach-Object { Get-Random -Maximum 10 })
$n1 = Post-Json "/api/nasabah" @{
  nama = "Demo Satu $acak"; nik = "3271$acak" + "11"; email = "demo1.$acak@example.com"
  no_hp = "081234567890"; alamat = "Jl. Demo No. 1"; tanggal_lahir = "1995-01-15"; status = "aktif"
} (New-Rid)
$n2 = Post-Json "/api/nasabah" @{
  nama = "Demo Dua $acak"; nik = "3272$acak" + "22"; email = "demo2.$acak@example.com"
  no_hp = "081298765432"; alamat = "Jl. Demo No. 2"; tanggal_lahir = "1993-05-20"; status = "aktif"
} (New-Rid)
Write-Host "[2] nasabah: #$($n1.id) $($n1.nama), #$($n2.id) $($n2.nama)"

# 3. Rekening untuk kedua nasabah
$r1 = Post-Json "/api/rekening" @{ nasabah_id = $n1.id; jenis = "tabungan"; saldo_awal = 0 } (New-Rid)
$r2 = Post-Json "/api/rekening" @{ nasabah_id = $n2.id; jenis = "tabungan"; saldo_awal = 0 } (New-Rid)
Write-Host "[3] rekening: $($r1.nomor) (#$($r1.id)), $($r2.nomor) (#$($r2.id))"

# 4. Setor dana
Post-Json "/api/rekening/$($r1.id)/setor" @{ jumlah = 1000000 } (New-Rid) | Out-Null
Post-Json "/api/rekening/$($r2.id)/setor" @{ jumlah = 250000 } (New-Rid) | Out-Null
Write-Host "[4] setoran: 1.000.000 -> #$($r1.id), 250.000 -> #$($r2.id)"

# 5. Transfer dengan SATU trace id (inilah yang dilacak utuh)
$transferRid = New-Rid
$idem = [guid]::NewGuid().ToString()
$t = Post-Json "/api/transaksi/transfer" @{
  dari_rekening_id = $r1.id; ke_rekening_id = $r2.id; jumlah = 25000; keterangan = "demo UTS kelompok 5"
} $transferRid @{ "Idempotency-Key" = $idem }
Write-Host "[5] transfer sukses: transaksi #$($t.transaksi.id), 25.000" -ForegroundColor Green
Write-Host "    TRACE ID = $transferRid" -ForegroundColor Yellow

# 6. Kirim ulang dengan kunci idempotensi sama: harus mengembalikan transaksi yang sama
$t2 = Post-Json "/api/transaksi/transfer" @{
  dari_rekening_id = $r1.id; ke_rekening_id = $r2.id; jumlah = 25000; keterangan = "demo UTS kelompok 5"
} (New-Rid) @{ "Idempotency-Key" = $idem }
Write-Host "[6] kirim ulang kunci sama -> transaksi #$($t2.transaksi.id) (harus sama: $($t.transaksi.id))"

# 7. Audit trail untuk trace transfer tersebut
$audit = Get-Json "/api/audit?request_id=$transferRid&limit=100"
Write-Host ""
Write-Host "[7] audit trail untuk trace $transferRid" -ForegroundColor Cyan
$audit.items | Select-Object created_at, service, actor, action, entity, entity_id, outcome | Format-Table -AutoSize

# 8. Log teknis satu transaksi (dari container)
Write-Host "[8] log teknis (grep trace) - jalankan:"
Write-Host "    docker compose -f deploy/docker-compose.yml logs nasabah rekening transaksi notifikasi audit | Select-String $transferRid" -ForegroundColor DarkGray
