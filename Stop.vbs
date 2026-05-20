' Stop.vbs — Windows のみ
' ダブルクリックで cmd.exe 経由により Stop.bat を実行します。
Option Explicit
Dim sh, fso, base
Set fso = CreateObject("Scripting.FileSystemObject")
Set sh = CreateObject("WScript.Shell")
base = fso.GetParentFolderName(WScript.ScriptFullName)
sh.Run "cmd.exe /c cd /d """ & base & """ && call Stop.bat", 1, False
