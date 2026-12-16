# Classic Outlook's local MAPI calendar; new Outlook does not expose this COM API.
$ErrorActionPreference = 'Stop'
[Console]::InputEncoding = [System.Text.UTF8Encoding]::new($false)
[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false)
try {
 $p = [Console]::In.ReadToEnd() | ConvertFrom-Json
 $outlook = New-Object -ComObject Outlook.Application
 $namespace = $outlook.GetNamespace('MAPI')
 $folders = @()
 function Visit-Folder($folder) {
  if ($folder.DefaultItemType -eq 1) { $script:folders += $folder }
  foreach ($child in $folder.Folders) { Visit-Folder $child }
 }
 foreach ($store in $namespace.Stores) { Visit-Folder ($store.GetRootFolder()) }
 if ($p.action -eq 'authorize') {
  $result = @($folders | ForEach-Object { @{id=$_.EntryID;name=$_.FolderPath;writable=$true} })
 } else {
  $folder = $folders | Where-Object {$_.EntryID -eq $p.calendar_id} | Select-Object -First 1
  if (-not $folder) { throw '目标 Outlook 日历不存在' }
  if ($p.action -eq 'list') {
   $from = [DateTimeOffset]::Parse($p.from).UtcDateTime
   $to = [DateTimeOffset]::Parse($p.to).UtcDateTime
   $items = $folder.Items
   $items.IncludeRecurrences = $false
   $result = @()
   foreach ($item in $items) {
    if ($item.IsRecurring) { continue }
    if ($item.EndUTC -le $from -or $item.StartUTC -ge $to) {continue}
    if ($result.Count -ge 2000) { throw '同步窗口超过 2000 个日程' }
    $marker = ''; if ($item.Body -match '\[(partner:[A-Za-z0-9_-]+)\]') {$marker = $Matches[1]}
    $notes = [regex]::Replace([string]$item.Body,'\r?\n?\[partner:[A-Za-z0-9_-]+\]','')
    if ($notes.Length -gt 4000) {$notes=$notes.Substring(0,4000)}
    $result += @{external_id=$item.EntryID;marker=$marker;title=$item.Subject;description=$notes;starts_at=$item.StartUTC.ToString("yyyy-MM-ddTHH:mm:ssZ");ends_at=$item.EndUTC.ToString("yyyy-MM-ddTHH:mm:ssZ");timezone='UTC';location=$item.Location}
   }
  } else {
   $e = $p.event; $mark = '[' + $p.marker + ']'; $item = $null
   if ($e.external_id) { try { $item = $namespace.GetItemFromID($e.external_id,$folder.StoreID) } catch { $item=$null } }
   if (-not $item) { foreach ($candidate in $folder.Items) {if (([string]$candidate.Body).Contains($mark)) {$item=$candidate;break}} }
   if ($item -and $item.Parent.EntryID -ne $folder.EntryID) {throw '日程不属于目标日历'}
   if ($item -and $item.IsRecurring) {throw '请在 Outlook 中处理重复日程的修改范围'}
   if ($p.action -eq 'delete') {if ($item) {$item.Delete()};$result=@{external_id=$e.external_id}}
   elseif ($p.action -eq 'upsert') {
    if (-not $item) {$item=$folder.Items.Add(1)}
    $item.Subject=$e.title; $item.Body=$e.description + "`r`n" + $mark; $item.Location=$e.location
    $item.StartUTC=[DateTimeOffset]::Parse($e.starts_at).UtcDateTime; $item.EndUTC=[DateTimeOffset]::Parse($e.ends_at).UtcDateTime
    if ($null -ne $e.remind_before_minutes) {$item.ReminderSet=$true;$item.ReminderMinutesBeforeStart=[int]$e.remind_before_minutes}
    $item.Save();$result=@{external_id=$item.EntryID}
   } else {throw '未知操作'}
  }
 }
 @{ok=$true;result=$result} | ConvertTo-Json -Depth 16 -Compress
} catch {
 @{ok=$false;error=('Outlook 操作未完成：'+$_.Exception.Message)} | ConvertTo-Json -Compress
}
